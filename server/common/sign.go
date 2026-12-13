package common

import (
	stdpath "path"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/yeqing-me/OpenList/v4/internal/setting"
	"github.com/yeqing-me/OpenList/v4/internal/sign"
)

func Sign(obj model.Obj, parent string, encrypt bool) string {
	if obj.IsDir() || (!encrypt && !setting.GetBool(conf.SignAll)) {
		return ""
	}
	return sign.Sign(stdpath.Join(parent, obj.GetName()))
}
