package middlewares

import (
	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/errs"
	"github.com/yeqing-me/OpenList/v4/internal/setting"
	"github.com/yeqing-me/OpenList/v4/server/common"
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
