package server

import (
	"errors"
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/errs"
)

func TestProtocolAuthError(t *testing.T) {
	busy := protocolAuthError(errors.New("database is locked (5) (SQLITE_BUSY)"))
	if !errors.Is(busy, errs.ErrDatabaseBusy) {
		t.Fatalf("busy = %v", busy)
	}
	internal := protocolAuthError(errors.New("disk I/O error"))
	if internal.Error() != "internal server error" {
		t.Fatalf("internal = %v", internal)
	}
	cred := protocolAuthError(errs.EmptyUsername)
	if !errors.Is(cred, errs.EmptyUsername) {
		t.Fatalf("credential error = %v", cred)
	}
}
