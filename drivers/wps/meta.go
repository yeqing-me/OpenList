package wps

import (
	"git.ovh.im/yeqing/OpenList/v4/internal/driver"
	"git.ovh.im/yeqing/OpenList/v4/internal/op"
)

type Addition struct {
	driver.RootPath
	Cookie   string `json:"cookie" required:"true"`
	Mode     string `json:"mode" type:"select" options:"Personal,Business" default:"Personal"`
	CustomUA string `json:"custom_ua"`
}

var config = driver.Config{
	Name:        "WPS",
	LocalSort:   true,
	DefaultRoot: "/",
	CheckStatus: true,
}

func init() {
	op.RegisterDriver(func() driver.Driver {
		return &Wps{}
	})
}
