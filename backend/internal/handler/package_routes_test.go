package handler

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestPackageRoutesNotSwallowed 导入导出路由不会被通配路由吞掉
func TestPackageRoutesNotSwallowed(t *testing.T) {
	mux := http.NewServeMux()

	// 标签
	mux.HandleFunc("GET /api/assets/tags", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tag-list"))
	})
	mux.HandleFunc("GET /api/assets/tags/export", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tag-export"))
	})
	mux.HandleFunc("GET /api/assets/tags/import/template", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tag-template"))
	})
	mux.HandleFunc("GET /api/assets/tags/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("tag-detail"))
	})

	// 材料
	mux.HandleFunc("GET /api/materials", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("material-list"))
	})
	mux.HandleFunc("GET /api/materials/export", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("material-export"))
	})
	mux.HandleFunc("GET /api/materials/import/template", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("material-template"))
	})
	mux.HandleFunc("GET /api/materials/{id}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("material-detail"))
	})

	// 机型配置
	mux.HandleFunc("GET /api/configs", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("config-list"))
	})
	mux.HandleFunc("GET /api/configs/export", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("config-export"))
	})
	mux.HandleFunc("GET /api/configs/import/template", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("config-template"))
	})
	mux.HandleFunc("GET /api/configs/{machineId}", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("config-detail"))
	})

	cases := []struct {
		path string
		want string
	}{
		{"/api/assets/tags", "tag-list"},
		{"/api/assets/tags/export", "tag-export"},
		{"/api/assets/tags/import/template", "tag-template"},
		{"/api/assets/tags/12", "tag-detail"},
		{"/api/materials", "material-list"},
		{"/api/materials/export", "material-export"},
		{"/api/materials/import/template", "material-template"},
		{"/api/materials/7", "material-detail"},
		{"/api/configs", "config-list"},
		{"/api/configs/export", "config-export"},
		{"/api/configs/import/template", "config-template"},
		{"/api/configs/M-1", "config-detail"},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		mux.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("%s 期望 200，实际 %d", c.path, rec.Code)
			continue
		}
		if got := rec.Body.String(); got != c.want {
			t.Errorf("%s 期望命中 %s，实际命中 %s", c.path, c.want, got)
		}
	}
}

// TestPackageTemplateEndpoints 模板端点应返回可下载的 ZIP 包
func TestPackageTemplateEndpoints(t *testing.T) {
	assetH := NewAssetHandler(nil)
	materialH := NewMaterialHandler(nil, nil, nil)
	configH := NewConfigHandler(nil)

	cases := []struct {
		name string
		path string
		// handler 返回响应
		handler http.HandlerFunc
	}{
		{"标签模板", "/api/assets/tags/import/template", assetH.downloadTagImportTemplate},
		{"材料模板", "/api/materials/import/template", materialH.downloadMaterialImportTemplate},
		{"机型配置模板", "/api/configs/import/template", configH.downloadConfigImportTemplate},
	}

	for _, c := range cases {
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, c.path, nil)
		c.handler(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("%s 期望 200，实际 %d", c.name, rec.Code)
			continue
		}
		if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
			t.Errorf("%s Content-Type 期望 application/zip，实际 %s", c.name, ct)
		}
		if cd := rec.Header().Get("Content-Disposition"); cd == "" {
			t.Errorf("%s 缺少 Content-Disposition 响应头", c.name)
		}

		body := rec.Body.Bytes()
		if len(body) == 0 {
			t.Errorf("%s 响应体为空", c.name)
			continue
		}
		if _, err := zip.NewReader(bytes.NewReader(body), int64(len(body))); err != nil {
			t.Errorf("%s 返回内容不是合法 ZIP: %v", c.name, err)
		}
	}
}
