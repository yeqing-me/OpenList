package common

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"maps"

	"github.com/yeqing-me/OpenList/v4/internal/conf"
	"github.com/yeqing-me/OpenList/v4/internal/model"
	"github.com/yeqing-me/OpenList/v4/internal/net"
	"github.com/yeqing-me/OpenList/v4/internal/sign"
	"github.com/yeqing-me/OpenList/v4/internal/stream"
	"github.com/yeqing-me/OpenList/v4/pkg/utils"
)

var passthroughResponseHeaders = map[string]struct{}{
	"accept-ranges":       {},
	"cache-control":       {},
	"content-disposition": {},
	"content-encoding":    {},
	"content-language":    {},
	"content-length":      {},
	"content-location":    {},
	"content-md5":         {},
	"content-range":       {},
	"content-type":        {},
	"etag":                {},
	"expires":             {},
	"last-modified":       {},
	"vary":                {},
}

func Proxy(w http.ResponseWriter, r *http.Request, link *model.Link, file model.Obj) error {
	// if link.MFile != nil {
	// 	attachHeader(w, file, link)
	// 	http.ServeContent(w, r, file.GetName(), file.ModTime(), link.MFile)
	// 	return nil
	// }

	if link.Concurrency > 0 || link.PartSize > 0 {
		attachHeader(w, file, link)
		size := link.ContentLength
		if size <= 0 {
			size = file.GetSize()
		}
		rrf, _ := stream.GetRangeReaderFromLink(size, link)
		if link.RangeReader == nil {
			r = r.WithContext(context.WithValue(r.Context(), conf.RequestHeaderKey, r.Header))
		}
		return net.ServeHTTP(w, r, file.GetName(), file.ModTime(), size, rrf)
	}

	if link.RangeReader != nil {
		attachHeader(w, file, link)
		size := link.ContentLength
		if size <= 0 {
			size = file.GetSize()
		}
		return net.ServeHTTP(w, r, file.GetName(), file.ModTime(), size, link.RangeReader)
	}

	//transparent proxy
	header := net.ProcessHeader(r.Header, link.Header)
	res, err := net.RequestHttp(r.Context(), r.Method, header, link.URL)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	copyResponseHeaders(w.Header(), res.Header)
	if disposition, ok := ContentDisposition(file.GetName()); ok {
		w.Header().Set("Content-Disposition", disposition)
	}
	if contentType, ok := ExtensionContentType(file.GetName()); ok {
		w.Header().Set("Content-Type", contentType)
	}
	w.WriteHeader(res.StatusCode)
	if r.Method == http.MethodHead {
		return nil
	}
	_, err = utils.CopyWithBuffer(w, &stream.RateLimitReader{
		Reader:  res.Body,
		Limiter: stream.ServerDownloadLimit,
		Ctx:     r.Context(),
	})
	return err
}
func copyResponseHeaders(dst, src http.Header) {
	if conf.PassResponseHeadersEnabled() {
		maps.Copy(dst, src)
		return
	}
	for key, values := range src {
		if _, ok := passthroughResponseHeaders[strings.ToLower(key)]; ok {
			dst[key] = values
		}
	}
}

func ExtensionContentType(fileName string) (string, bool) {
	if !conf.ContentTypeByExtensionEnabled() {
		return "", false
	}
	if contentType, ok := conf.GetContentTypeByExtension(utils.Ext(fileName)); ok {
		return contentType, true
	}
	return utils.GetMimeType(fileName), true
}

func ContentDisposition(fileName string) (string, bool) {
	switch conf.GetFileOpenMode() {
	case conf.FileOpenModeInline:
		return "inline", true
	case conf.FileOpenModeDownload:
		return utils.GenerateContentDisposition(fileName), true
	default:
		return "", false
	}
}

func attachHeader(w http.ResponseWriter, file model.Obj, link *model.Link) {
	fileName := file.GetName()
	if disposition, ok := ContentDisposition(fileName); ok {
		w.Header().Set("Content-Disposition", disposition)
	}
	contentType := link.Header.Get("Content-Type")
	if len(contentType) == 0 {
		contentType = utils.GetMimeType(fileName)
	}
	if extensionType, ok := ExtensionContentType(fileName); ok {
		contentType = extensionType
	}
	w.Header().Set("Content-Type", contentType)
	size := link.ContentLength
	if size <= 0 {
		size = file.GetSize()
	}
	w.Header().Set("Etag", GetEtag(file, size))
}
func GetEtag(file model.Obj, size int64) string {
	hash := ""
	for _, v := range file.GetHash().Export() {
		if v > hash {
			hash = v
		}
	}
	if len(hash) > 0 {
		return fmt.Sprintf(`"%s"`, hash)
	}
	// Storage backends may not preserve sub-second timestamps across cache
	// refreshes, so only use the reproducible second precision here.
	return fmt.Sprintf(`"%x-%x"`, file.ModTime().Unix(), size)
}

func ProxyRange(ctx context.Context, link *model.Link, size int64) *model.Link {
	if link.RangeReader == nil && !strings.HasPrefix(link.URL, GetApiUrl(ctx)+"/") {
		if link.ContentLength > 0 {
			size = link.ContentLength
		}
		rrf, err := stream.GetRangeReaderFromLink(size, link)
		if err == nil {
			return &model.Link{
				RangeReader:   rrf,
				ContentLength: size,
			}
		}
	}
	return link
}

type InterceptResponseWriter struct {
	http.ResponseWriter
	io.Writer
}

func (iw *InterceptResponseWriter) Write(p []byte) (int, error) {
	return iw.Writer.Write(p)
}

type WrittenResponseWriter struct {
	http.ResponseWriter
	written bool
}

func (ww *WrittenResponseWriter) Write(p []byte) (int, error) {
	n, err := ww.ResponseWriter.Write(p)
	if !ww.written && n > 0 {
		ww.written = true
	}
	return n, err
}

func (ww *WrittenResponseWriter) IsWritten() bool {
	return ww.written
}

func GenerateDownProxyURL(storage *model.Storage, reqPath string) string {
	if storage.DownProxyURL == "" {
		return ""
	}
	query := ""
	if !storage.DisableProxySign {
		query = "?sign=" + sign.Sign(reqPath)
	}
	return fmt.Sprintf("%s%s%s",
		strings.Split(storage.DownProxyURL, "\n")[0],
		utils.EncodePath(reqPath, true),
		query,
	)
}
