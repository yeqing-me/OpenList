package op

import (
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/db"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestGetPublicSettingsMapGuestLoginEnabled(t *testing.T) {
	database, err := gorm.Open(sqlite.Open("file:"+t.Name()+"?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	conf.Conf = conf.DefaultConfig(t.TempDir())
	db.Init(database)
	t.Cleanup(func() {
		guestUser = nil
		Cache.ClearAll()
	})

	guest := &model.User{
		Username: "guest",
		Role:     model.GUEST,
		Disabled: true,
	}
	if err := db.CreateUser(guest); err != nil {
		t.Fatal(err)
	}
	guestUser = nil
	if got := GetPublicSettingsMap()["guest_login_enabled"]; got != "false" {
		t.Fatalf("guest_login_enabled = %q, want false", got)
	}

	guest.Disabled = false
	if err := UpdateUser(guest); err != nil {
		t.Fatal(err)
	}
	if got := GetPublicSettingsMap()["guest_login_enabled"]; got != "true" {
		t.Fatalf("guest_login_enabled = %q, want true", got)
	}
}
