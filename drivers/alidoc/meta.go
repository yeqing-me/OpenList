package alidoc

import (
	"git.ovh.im/yeqing/OpenList/v4/internal/driver"
	"git.ovh.im/yeqing/OpenList/v4/internal/op"
)

type Addition struct {
	driver.RootID
	Cookie string `json:"cookie" type:"text" required:"true" help:"钉钉文档网页 Cookie"`
}

var config = driver.Config{
	Name:        "AliDoc",
	LocalSort:   true,
	DefaultRoot: "",
}

func init() {
	op.RegisterDriver(func() driver.Driver {
		return &AliDoc{}
	})
}
