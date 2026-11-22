package middlewares

import (
	"git.ovh.im/yeqing/OpenList/v4/internal/conf"
	"git.ovh.im/yeqing/OpenList/v4/internal/errs"
	"git.ovh.im/yeqing/OpenList/v4/internal/setting"
	"git.ovh.im/yeqing/OpenList/v4/server/common"
	"github.com/gin-gonic/gin"
)

func SearchIndex(c *gin.Context) {
	mode := setting.GetStr(conf.SearchIndex)
	if mode == "none" {
		common.ErrorResp(c, errs.SearchNotAvailable, 404)
		c.Abort()
	} else {
		c.Next()
	}
}
