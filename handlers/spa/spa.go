package spa

import (
	"io/fs"
	"net/http"
	"strings"

	"go.laravel.com/web"

	"app/internal/static"
)

var dist, _ = fs.Sub(static.Dist, "dist")

func Show(r *web.Request) *web.Response {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return web.Abort(http.StatusNotFound)
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if info, err := fs.Stat(dist, name); name == "" || err != nil || info.IsDir() {
		name = "index.html"
	}
	body, err := fs.ReadFile(dist, name)
	if err != nil {
		return web.Fail(err)
	}
	res := web.HTML(string(body))
	if ctype := contentType(name); ctype != "" {
		res = res.WithHeader("Content-Type", ctype)
	}
	return res
}

func contentType(name string) string {
	switch {
	case strings.HasSuffix(name, ".js"):
		return "text/javascript; charset=utf-8"
	case strings.HasSuffix(name, ".css"):
		return "text/css; charset=utf-8"
	case strings.HasSuffix(name, ".json"):
		return "application/json"
	case strings.HasSuffix(name, ".svg"):
		return "image/svg+xml"
	case strings.HasSuffix(name, ".woff2"):
		return "font/woff2"
	}
	return ""
}
