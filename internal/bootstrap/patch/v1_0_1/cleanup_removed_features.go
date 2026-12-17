package v1_0_1

import (
	"github.com/yeqing-me/OpenList/v4/internal/db"
	"github.com/yeqing-me/OpenList/v4/internal/op"
	"github.com/yeqing-me/OpenList/v4/pkg/utils"
)

// CleanupRemovedFeatures removes settings, tables, task rows and columns left
// behind by features that have been removed from OpenList, including the media
// library, transcode, seed, offline download, SSO, LDAP, announcement, preview,
// package download, sharing and open-write features.
func CleanupRemovedFeatures() {
	if err := db.CleanupRemovedFeatures(); err != nil {
		utils.Log.Errorf("[CleanupRemovedFeatures] failed to remove legacy data: %v", err)
		return
	}
	op.SettingCacheUpdate()
}
