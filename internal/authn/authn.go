package authn

import (
	"fmt"
	"net/url"

	"git.ovh.im/yeqing/OpenList/v4/internal/conf"
	"git.ovh.im/yeqing/OpenList/v4/internal/setting"
	"github.com/gin-gonic/gin"
	"github.com/go-webauthn/webauthn/webauthn"
)

func NewAuthnInstance(c *gin.Context) (*webauthn.WebAuthn, error) {
	siteUrl, err := url.Parse(conf.GetApiUrl(c.Request.Context()))
	if err != nil {
		return nil, err
	}
	return webauthn.New(&webauthn.Config{
		RPDisplayName: setting.GetStr(conf.SiteTitle),
		RPID:          siteUrl.Hostname(),
		//RPOrigin:      siteUrl.String(),
		RPOrigins: []string{fmt.Sprintf("%s://%s", siteUrl.Scheme, siteUrl.Host)},
		// RPOrigin: "http://localhost:5173"
	})
}
