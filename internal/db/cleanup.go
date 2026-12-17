package db

import (
	"errors"
	"fmt"

	"github.com/yeqing-me/OpenList/v4/internal/model"
	"gorm.io/gorm/schema"
)

var removedFeatureTables = []string{
	"emby_devices",
	"media_annotations",
	"media_app_keys",
	"media_configs",
	"media_items",
	"media_playlist_items",
	"media_playlists",
	"media_scan_paths",
	"media_user_data",
	"sharing_dbs",
}

var removedFeatureTaskKeys = []string{"download", "transfer"}

// CleanupRemovedFeatures removes database artifacts left by features that are
// no longer part of OpenList: deprecated settings, legacy task rows, removed
// tables and columns.
func CleanupRemovedFeatures() error {
	var errs []error

	if err := db.Where(fmt.Sprintf("%s = ?", columnName("flag")), model.DEPRECATED).
		Delete(&model.SettingItem{}).Error; err != nil {
		errs = append(errs, fmt.Errorf("delete deprecated settings: %w", err))
	}

	if err := db.Where(fmt.Sprintf("%s IN ?", columnName("key")), removedFeatureTaskKeys).
		Delete(&model.TaskItem{}).Error; err != nil {
		errs = append(errs, fmt.Errorf("delete legacy task items: %w", err))
	}

	migrator := db.Migrator()
	for _, base := range removedFeatureTables {
		table := legacyTableName(base)
		if !migrator.HasTable(table) {
			continue
		}
		if err := migrator.DropTable(table); err != nil {
			errs = append(errs, fmt.Errorf("drop legacy table %s: %w", table, err))
		}
	}

	for _, column := range []struct {
		model  any
		name   string
		column string
	}{
		{&model.User{}, "User", "sso_id"},
		{&model.User{}, "User", "allow_ldap"},
		{&model.Storage{}, "Storage", "seed_policy"},
		{&model.Meta{}, "Meta", "write"},
		{&model.Meta{}, "Meta", "w_sub"},
	} {
		if !migrator.HasColumn(column.model, column.column) {
			continue
		}
		if err := migrator.DropColumn(column.model, column.column); err != nil {
			errs = append(errs, fmt.Errorf("drop legacy column %s.%s: %w", column.name, column.column, err))
		}
	}

	return errors.Join(errs...)
}

func legacyTableName(base string) string {
	switch ns := db.NamingStrategy.(type) {
	case schema.NamingStrategy:
		return ns.TablePrefix + base
	case *schema.NamingStrategy:
		return ns.TablePrefix + base
	default:
		return base
	}
}
