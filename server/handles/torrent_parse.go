package handles

import (
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/pkg/torrent"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

// maxTorrentBase64Len is the max allowed Base64-encoded torrent size (~10MB decoded)
const maxTorrentBase64Len = 14 * 1024 * 1024

func validateParsedTorrent(t *torrent.Torrent) error {
	if len(t.Info.Pieces)%20 != 0 {
		return fmt.Errorf("invalid torrent pieces: length must be a multiple of 20")
	}
	return nil
}

// ParseTorrentReq 解析 torrent 文件请求
type ParseTorrentReq struct {
	// TorrentData Base64 编码的 torrent 文件内容
	TorrentData string `json:"torrent_data" binding:"required"`
}

// ParseTorrentResp 解析 torrent 文件响应
type ParseTorrentResp struct {
	Name        string            `json:"name"`
	TotalSize   int64             `json:"total_size"`
	PieceLength int64             `json:"piece_length"`
	PieceCount  int               `json:"piece_count"`
	InfoHash    string            `json:"info_hash"`
	Files       []TorrentFileInfo `json:"files"`
	HasCAS      bool              `json:"has_cas"`
	CAS         *CASInfoResp      `json:"cas,omitempty"`
}

// TorrentFileInfo torrent 中的文件信息
type TorrentFileInfo struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

// CASInfoResp CAS 信息响应
type CASInfoResp struct {
	FileMD5   string `json:"file_md5"`
	SliceMD5  string `json:"slice_md5"`
	SliceSize int64  `json:"slice_size"`
	Cloud     string `json:"cloud"`
}

// ParseTorrent 解析 torrent 文件，返回文件列表等信息
func ParseTorrent(c *gin.Context) {
	var req ParseTorrentReq
	if err := c.ShouldBind(&req); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}

	if len(req.TorrentData) > maxTorrentBase64Len {
		common.ErrorResp(c, fmt.Errorf("torrent data is too large (max 10MB)"), 400)
		return
	}

	torrentData, err := base64.StdEncoding.DecodeString(req.TorrentData)
	if err != nil {
		common.ErrorResp(c, fmt.Errorf("invalid base64 data: %w", err), 400)
		return
	}

	t, err := torrent.Decode(torrentData)
	if err != nil {
		common.ErrorResp(c, fmt.Errorf("failed to parse torrent: %w", err), 400)
		return
	}
	if err := validateParsedTorrent(t); err != nil {
		common.ErrorResp(c, err, 400)
		return
	}

	resp := ParseTorrentResp{
		Name:        t.Info.Name,
		TotalSize:   t.GetTotalSize(),
		PieceLength: t.Info.PieceLength,
		PieceCount:  len(t.Info.Pieces) / 20,
		InfoHash:    t.GetInfoHashHex(),
		HasCAS:      t.HasCASInfo(),
	}

	if len(t.Info.Files) > 0 {
		resp.Files = make([]TorrentFileInfo, 0, len(t.Info.Files))
		for _, f := range t.Info.Files {
			resp.Files = append(resp.Files, TorrentFileInfo{
				Path: strings.Join(f.Path, "/"),
				Size: f.Length,
			})
		}
	} else {
		resp.Files = []TorrentFileInfo{
			{Path: t.Info.Name, Size: t.Info.Length},
		}
	}

	if t.HasCASInfo() {
		resp.CAS = &CASInfoResp{
			FileMD5:   t.CAS.FileMD5,
			SliceMD5:  t.CAS.SliceMD5,
			SliceSize: t.CAS.SliceSize,
			Cloud:     t.CAS.Cloud,
		}
	}

	common.SuccessResp(c, resp)
}
