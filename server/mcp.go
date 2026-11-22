package server

import (
	"git.ovh.im/yeqing/OpenList/v4/internal/conf"
	"git.ovh.im/yeqing/OpenList/v4/server/common"
	"git.ovh.im/yeqing/OpenList/v4/server/mcp"
	"github.com/gin-gonic/gin"
)

func MCP(g *gin.RouterGroup) {
	if !conf.Conf.MCP.Enable {
		g.Any("/mcp", func(c *gin.Context) {
			common.ErrorStrResp(c, "MCP server is not enabled", 403)
		})
		return
	}
	mcp.Register(g)
}
