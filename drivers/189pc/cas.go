package _189pc

import (
	"errors"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/internal/errs"
	"github.com/OpenListTeam/OpenList/v4/pkg/torrent"
)

// casSliceDigest returns the final slice MD5 digest used by Cloud189 dedup.
// An explicit digest wins; otherwise it is derived from the per-slice MD5 list,
// and a single-slice file falls back to its whole-file MD5.
func casSliceDigest(fileMD5, sliceMD5 string, sliceMD5s []string) string {
	if digest := strings.TrimSpace(sliceMD5); digest != "" {
		return strings.ToUpper(digest)
	}
	if len(sliceMD5s) > 0 {
		return torrent.SliceMD5FromPieces(sliceMD5s, fileMD5)
	}
	return strings.ToUpper(fileMD5)
}

// wrapRapidUploadError translates an account-level flow limit into a typed,
// readable error.
func wrapRapidUploadError(err error) error {
	if isDayFlowOverLimited(err) {
		return wrapDayFlowOverLimit(err)
	}
	return err
}

func wrapDayFlowOverLimit(err error) error {
	return errs.NewErr(errs.DailyFlowLimitExceeded,
		"the 189 account has used up its daily upload flow; retry after the daily reset or switch account/membership (%v)", err)
}

// isDayFlowOverLimited reports whether the drive refused the request because the
// account's daily upload/transfer flow is exhausted (UserDayFlowOverLimited).
func isDayFlowOverLimited(err error) bool {
	var respErr *RespErr
	if !errors.As(err, &respErr) {
		return false
	}
	text := strings.ToLower(strings.Join([]string{
		respErr.Code, respErr.Msg, respErr.Message, respErr.ErrorMsg, respErr.ResMessage,
	}, " "))
	return strings.Contains(text, "userdayflowoverlimited") || strings.Contains(text, "flow is out")
}
