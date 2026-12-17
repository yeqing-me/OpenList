package db

import (
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/model"
)

func TestCleanupRemovedFeatures(t *testing.T) {
	previousConfig := conf.Conf
	conf.Conf = conf.DefaultConfig("data")
	t.Cleanup(func() { conf.Conf = previousConfig })

	d := openTestDB(t, "ol_")
	db = d

	if err := d.AutoMigrate(&model.User{}, &model.Storage{}, &model.Meta{}, &model.SettingItem{}, &model.TaskItem{}); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		"ALTER TABLE `ol_users` ADD COLUMN `sso_id` text",
		"ALTER TABLE `ol_users` ADD COLUMN `allow_ldap` numeric",
		"ALTER TABLE `ol_storages` ADD COLUMN `seed_policy` text",
		"ALTER TABLE `ol_meta` ADD COLUMN `write` numeric",
		"ALTER TABLE `ol_meta` ADD COLUMN `w_sub` numeric",
	} {
		if err := d.Exec(statement).Error; err != nil {
			t.Fatal(err)
		}
	}

	user := model.User{
		Username:   "alice",
		BasePath:   "/",
		Role:       model.GENERAL,
		Permission: 1,
		Authn:      "[]",
	}
	if err := d.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	if err := d.Exec("UPDATE `ol_users` SET `sso_id` = ?, `allow_ldap` = ? WHERE `id` = ?", "sso-1", 1, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	storage := model.Storage{MountPath: "/test", Driver: "Local", Addition: "{}"}
	if err := d.Create(&storage).Error; err != nil {
		t.Fatal(err)
	}
	if err := d.Exec("UPDATE `ol_storages` SET `seed_policy` = ? WHERE `id` = ?", "inherit", storage.ID).Error; err != nil {
		t.Fatal(err)
	}
	meta := model.Meta{Path: "/folder", ReadUsers: []uint{1}}
	if err := d.Create(&meta).Error; err != nil {
		t.Fatal(err)
	}
	if err := d.Exec("UPDATE `ol_meta` SET `write` = ?, `w_sub` = ? WHERE `id` = ?", 1, 1, meta.ID).Error; err != nil {
		t.Fatal(err)
	}

	activeSetting := model.SettingItem{Key: "site_title", Value: "OpenList", Type: "string", Group: model.SITE}
	deprecatedSetting := model.SettingItem{Key: "media_enabled", Value: "true", Type: "bool", Group: 12, Flag: model.DEPRECATED}
	if err := d.Create(&activeSetting).Error; err != nil {
		t.Fatal(err)
	}
	if err := d.Create(&deprecatedSetting).Error; err != nil {
		t.Fatal(err)
	}

	for _, key := range []string{"copy", "move", "download", "transfer"} {
		if err := d.Create(&model.TaskItem{Key: key, PersistData: "[]"}).Error; err != nil {
			t.Fatal(err)
		}
	}

	for _, name := range removedFeatureTables {
		if err := d.Exec("CREATE TABLE `ol_" + name + "` (`id` integer)").Error; err != nil {
			t.Fatal(err)
		}
	}

	if err := CleanupRemovedFeatures(); err != nil {
		t.Fatalf("CleanupRemovedFeatures() error = %v", err)
	}

	var gotSetting model.SettingItem
	if err := d.Where(&model.SettingItem{Key: activeSetting.Key}).First(&gotSetting).Error; err != nil {
		t.Errorf("active setting removed: %v", err)
	}
	if err := d.Where(&model.SettingItem{Key: deprecatedSetting.Key}).First(&gotSetting).Error; err == nil {
		t.Error("deprecated setting was not removed")
	}

	var tasks []model.TaskItem
	if err := d.Order("key").Find(&tasks).Error; err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 2 || tasks[0].Key != "copy" || tasks[1].Key != "move" {
		t.Errorf("remaining tasks = %+v, want copy and move", tasks)
	}

	migrator := d.Migrator()
	for _, name := range removedFeatureTables {
		if migrator.HasTable("ol_" + name) {
			t.Errorf("legacy table ol_%s still exists", name)
		}
	}
	for _, column := range []struct {
		model  any
		column string
	}{
		{&model.User{}, "sso_id"},
		{&model.User{}, "allow_ldap"},
		{&model.Storage{}, "seed_policy"},
		{&model.Meta{}, "write"},
		{&model.Meta{}, "w_sub"},
	} {
		if migrator.HasColumn(column.model, column.column) {
			t.Errorf("legacy column %s still exists", column.column)
		}
	}

	var gotUser model.User
	if err := d.First(&gotUser, user.ID).Error; err != nil {
		t.Fatalf("user row lost after column cleanup: %v", err)
	}
	if gotUser.Username != user.Username || gotUser.BasePath != user.BasePath {
		t.Errorf("user row changed: %+v", gotUser)
	}
	var gotStorage model.Storage
	if err := d.First(&gotStorage, storage.ID).Error; err != nil {
		t.Fatalf("storage row lost after column cleanup: %v", err)
	}
	if gotStorage.MountPath != storage.MountPath || gotStorage.Driver != storage.Driver {
		t.Errorf("storage row changed: %+v", gotStorage)
	}
	var gotMeta model.Meta
	if err := d.First(&gotMeta, meta.ID).Error; err != nil {
		t.Fatalf("meta row lost after column cleanup: %v", err)
	}
	if gotMeta.Path != meta.Path {
		t.Errorf("meta row changed: %+v", gotMeta)
	}

	if err := CleanupRemovedFeatures(); err != nil {
		t.Fatalf("second CleanupRemovedFeatures() error = %v", err)
	}
}
