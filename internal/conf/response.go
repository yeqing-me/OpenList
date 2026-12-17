package conf

import (
	"strings"
	"sync/atomic"
)

var (
	fileOpenMode           atomic.Pointer[string]
	passResponseHeaders    atomic.Bool
	contentTypeByExtension atomic.Bool
	contentTypeMapping     atomic.Pointer[map[string]string]
)

func init() {
	mode := FileOpenModeFollowUpstream
	fileOpenMode.Store(&mode)
	passResponseHeaders.Store(true)
}

func SetFileOpenMode(mode string) {
	switch mode {
	case FileOpenModeFollowUpstream, FileOpenModeInline, FileOpenModeDownload:
	default:
		mode = FileOpenModeFollowUpstream
	}
	fileOpenMode.Store(&mode)
}

func GetFileOpenMode() string {
	if mode := fileOpenMode.Load(); mode != nil {
		return *mode
	}
	return FileOpenModeFollowUpstream
}

func SetPassResponseHeadersEnabled(enabled bool) {
	passResponseHeaders.Store(enabled)
}

func PassResponseHeadersEnabled() bool {
	return passResponseHeaders.Load()
}

func SetContentTypeByExtensionEnabled(enabled bool) {
	contentTypeByExtension.Store(enabled)
}

func ContentTypeByExtensionEnabled() bool {
	return contentTypeByExtension.Load()
}

func SetContentTypeMapping(mapping map[string]string) {
	contentTypeMapping.Store(&mapping)
}

func GetContentTypeByExtension(ext string) (string, bool) {
	ext = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(ext), "."))
	if ext == "" {
		return "", false
	}
	mapping := contentTypeMapping.Load()
	if mapping == nil {
		return "", false
	}
	contentType, ok := (*mapping)[ext]
	return contentType, ok
}
