package common

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/yeqing-me/OpenList/v4/pkg/utils"
)

func TestProxyOverridesUpstreamContentDisposition(t *testing.T) {
	previousConfig := conf.Conf
	conf.Conf = conf.DefaultConfig("data")
	conf.SetFileOpenMode(conf.FileOpenModeDownload)
	t.Cleanup(func() {
		conf.Conf = previousConfig
		conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream)
	})

	const content = "archive content"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="download"`)
		w.Header().Set("Content-Type", "application/x-rar-compressed")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, content)
	}))
	t.Cleanup(upstream.Close)

	file := &model.Object{
		Name: "测试文件.rar",
		Size: int64(len(content)),
	}
	link := &model.Link{URL: upstream.URL}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sd/example", nil)

	err := Proxy(recorder, request, link, file)
	if err != nil {
		t.Fatalf("Proxy() error = %v", err)
	}
	if got, want := recorder.Code, http.StatusOK; got != want {
		t.Fatalf("status code = %d, want %d", got, want)
	}
	if got, want := recorder.Header().Get("Content-Disposition"), utils.GenerateContentDisposition(file.GetName()); got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/x-rar-compressed"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
	if got, want := recorder.Body.String(), content; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
}

func TestProxyFiltersUpstreamPrivateHeadersWhenDisabled(t *testing.T) {
	conf.SetPassResponseHeadersEnabled(false)
	t.Cleanup(func() { conf.SetPassResponseHeadersEnabled(true) })

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Upstream-Private", "secret")
		w.Header().Set("X-Amz-Request-Id", "request-id")
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="upstream.pdf"`)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "content")
	}))
	t.Cleanup(upstream.Close)

	file := &model.Object{Name: "document.pdf", Size: 7}
	link := &model.Link{URL: upstream.URL}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sd/document.pdf", nil)

	if err := Proxy(recorder, request, link, file); err != nil {
		t.Fatalf("Proxy() error = %v", err)
	}
	for _, header := range []string{"X-Upstream-Private", "X-Amz-Request-Id"} {
		if got := recorder.Header().Get(header); got != "" {
			t.Errorf("%s must not be passed through, got %q", header, got)
		}
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/pdf"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

func TestProxyContentTypeByExtensionOverridesUpstream(t *testing.T) {
	conf.SetContentTypeByExtensionEnabled(true)
	conf.SetContentTypeMapping(map[string]string{"json": "application/json; charset=utf-8"})
	t.Cleanup(func() {
		conf.SetContentTypeByExtensionEnabled(false)
		conf.SetContentTypeMapping(nil)
	})

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, `{"ok":true}`)
	}))
	t.Cleanup(upstream.Close)

	file := &model.Object{Name: "data.json", Size: 11}
	link := &model.Link{URL: upstream.URL}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sd/data.json", nil)

	if err := Proxy(recorder, request, link, file); err != nil {
		t.Fatalf("Proxy() error = %v", err)
	}
	if got, want := recorder.Header().Get("Content-Type"), "application/json; charset=utf-8"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}

func TestProxyFollowsUpstreamContentDisposition(t *testing.T) {
	conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream)
	t.Cleanup(func() { conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream) })

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `inline; filename="upstream.pdf"`)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "content")
	}))
	t.Cleanup(upstream.Close)

	file := &model.Object{Name: "document.pdf", Size: 7}
	link := &model.Link{URL: upstream.URL}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sd/document.pdf", nil)

	if err := Proxy(recorder, request, link, file); err != nil {
		t.Fatalf("Proxy() error = %v", err)
	}
	if got, want := recorder.Header().Get("Content-Disposition"), `inline; filename="upstream.pdf"`; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}

func TestProxyInlineContentDisposition(t *testing.T) {
	conf.SetFileOpenMode(conf.FileOpenModeInline)
	t.Cleanup(func() { conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream) })

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Disposition", `attachment; filename="upstream.pdf"`)
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, "content")
	}))
	t.Cleanup(upstream.Close)

	file := &model.Object{Name: "document.pdf", Size: 7}
	link := &model.Link{URL: upstream.URL}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/sd/document.pdf", nil)

	if err := Proxy(recorder, request, link, file); err != nil {
		t.Fatalf("Proxy() error = %v", err)
	}
	if got, want := recorder.Header().Get("Content-Disposition"), "inline"; got != want {
		t.Errorf("Content-Disposition = %q, want %q", got, want)
	}
}

func TestContentDispositionModes(t *testing.T) {
	t.Cleanup(func() { conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream) })

	conf.SetFileOpenMode(conf.FileOpenModeFollowUpstream)
	if got, ok := ContentDisposition("a.pdf"); ok || got != "" {
		t.Errorf("follow upstream ContentDisposition() = %q, %v; want empty, false", got, ok)
	}
	conf.SetFileOpenMode(conf.FileOpenModeInline)
	if got, ok := ContentDisposition("a.pdf"); !ok || got != "inline" {
		t.Errorf("inline ContentDisposition() = %q, %v; want inline, true", got, ok)
	}
	conf.SetFileOpenMode(conf.FileOpenModeDownload)
	if got, ok := ContentDisposition("a.pdf"); !ok || got != utils.GenerateContentDisposition("a.pdf") {
		t.Errorf("download ContentDisposition() = %q, %v; want attachment, true", got, ok)
	}
}

func TestAttachHeaderUsesExtensionContentType(t *testing.T) {
	conf.SetContentTypeByExtensionEnabled(true)
	conf.SetContentTypeMapping(map[string]string{"json": "application/json; charset=utf-8"})
	t.Cleanup(func() {
		conf.SetContentTypeByExtensionEnabled(false)
		conf.SetContentTypeMapping(nil)
	})

	recorder := httptest.NewRecorder()
	link := &model.Link{Header: http.Header{"Content-Type": {"text/plain"}}}
	attachHeader(recorder, &model.Object{Name: "data.json"}, link)

	if got, want := recorder.Header().Get("Content-Type"), "application/json; charset=utf-8"; got != want {
		t.Errorf("Content-Type = %q, want %q", got, want)
	}
}
