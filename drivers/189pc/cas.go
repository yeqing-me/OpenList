package _189pc

import (
	"strings"

	"github.com/yeqing-me/OpenList/v4/pkg/torrent"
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
