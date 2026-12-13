package common

import (
	"errors"
	"testing"

	pkgerr "github.com/pkg/errors"
	"github.com/yeqing-me/OpenList/v4/internal/errs"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"gorm.io/gorm"
)

func TestClassifyUserLookupError(t *testing.T) {
	busy := ClassifyUserLookupError(errors.New("database is locked (5) (SQLITE_BUSY)"))
	if busy.Code != 503 || busy.Message != model.DatabaseTemporarilyUnavailable || busy.CountAsAuthFailure {
		t.Fatalf("busy = %+v", busy)
	}

	nested := ClassifyUserLookupError(errors.New("cannot start a transaction within a transaction (1)"))
	if nested.Code != 503 || nested.CountAsAuthFailure {
		t.Fatalf("nested = %+v", nested)
	}

	missing := ClassifyUserLookupError(pkgerr.Wrapf(gorm.ErrRecordNotFound, "failed find user"))
	if missing.Code != 401 || missing.Message != model.InvalidUsernameOrPassword || !missing.CountAsAuthFailure {
		t.Fatalf("missing = %+v", missing)
	}

	other := ClassifyUserLookupError(errors.New("disk I/O error"))
	if other.Code != 500 || other.CountAsAuthFailure || other.Message != "internal server error" {
		t.Fatalf("other = %+v", other)
	}
	if other.Message == "disk I/O error" {
		t.Fatal("client message leaked the database error")
	}
}

func TestClassifyAuthErrorEmptyUsernameIsCredentialFailure(t *testing.T) {
	got := ClassifyAuthError(errs.EmptyUsername)
	if got.Code != 401 || got.Message != model.InvalidUsernameOrPassword || !got.CountAsAuthFailure {
		t.Fatalf("ClassifyAuthError(empty username) = %+v, want 401 counted failure", got)
	}
}

func TestClassifyAuthErrorCredentialFailures(t *testing.T) {
	for _, err := range []error{errs.WrongPassword, errs.EmptyPassword} {
		got := ClassifyAuthError(err)
		if got.Code != 401 || !got.CountAsAuthFailure {
			t.Fatalf("ClassifyAuthError(%v) = %+v, want 401 counted failure", err, got)
		}
	}
}
