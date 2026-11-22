package common

import (
	stdpath "path"

	"git.ovh.im/yeqing/OpenList/v4/internal/conf"
	"git.ovh.im/yeqing/OpenList/v4/internal/model"
	"git.ovh.im/yeqing/OpenList/v4/internal/setting"
	"git.ovh.im/yeqing/OpenList/v4/internal/sign"
)

func Sign(obj model.Obj, parent string, encrypt bool) string {
	if obj.IsDir() || (!encrypt && !setting.GetBool(conf.SignAll)) {
		return ""
	}
	return sign.Sign(stdpath.Join(parent, obj.GetName()))
}
