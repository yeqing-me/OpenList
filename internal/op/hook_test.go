package op

import (
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/model"
)

func TestContentTypeMappingHookCachesNormalizedMapping(t *testing.T) {
	t.Cleanup(func() {
		conf.SetContentTypeMapping(nil)
		conf.SetContentTypeByExtensionEnabled(false)
		conf.SetPassResponseHeadersEnabled(true)
		conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream)
	})

	item := &model.SettingItem{
		Key:   conf.ContentTypeMapping,
		Value: `{"JSON": " application/json ", ".png": "image/png"}`,
	}
	hasHook, err := HandleSettingItemHook(item)
	if err != nil {
		t.Fatalf("HandleSettingItemHook() error = %v", err)
	}
	if !hasHook {
		t.Fatal("HandleSettingItemHook() hasHook = false, want true")
	}
	if got, ok := conf.GetContentTypeByExtension("json"); !ok || got != "application/json" {
		t.Errorf("GetContentTypeByExtension(json) = %q, %v; want application/json, true", got, ok)
	}
	if got, ok := conf.GetContentTypeByExtension("PNG"); !ok || got != "image/png" {
		t.Errorf("GetContentTypeByExtension(PNG) = %q, %v; want image/png, true", got, ok)
	}

	invalid := &model.SettingItem{Key: conf.ContentTypeMapping, Value: `{"json":`}
	if _, err := HandleSettingItemHook(invalid); err == nil {
		t.Fatal("HandleSettingItemHook() error = nil, want invalid JSON error")
	}
	if got, ok := conf.GetContentTypeByExtension("json"); !ok || got != "application/json" {
		t.Errorf("invalid mapping replaced cache: got %q, %v", got, ok)
	}
}

func TestFileOpenModeHookCachesMode(t *testing.T) {
	t.Cleanup(func() { conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream) })

	hasHook, err := HandleSettingItemHook(&model.SettingItem{
		Key:   conf.FileOpenMode,
		Value: conf.FileOpenModeInline,
	})
	if err != nil {
		t.Fatalf("HandleSettingItemHook() error = %v", err)
	}
	if !hasHook {
		t.Fatal("HandleSettingItemHook() hasHook = false, want true")
	}
	if got := conf.GetFileOpenMode(); got != conf.FileOpenModeInline {
		t.Errorf("GetFileOpenMode() = %q, want %q", got, conf.FileOpenModeInline)
	}
}
