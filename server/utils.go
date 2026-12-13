package server

import (
	"errors"

	"github.com/yeqing-me/OpenList/v4/internal/errs"
	"github.com/yeqing-me/OpenList/v4/server/common"
)

func protocolAuthError(err error) error {
	if errs.IsDatabaseBusy(err) {
		return errs.ErrDatabaseBusy
	}
	if common.ClassifyAuthError(err).Code >= 500 {
		return errors.New("internal server error")
	}
	return err
}
