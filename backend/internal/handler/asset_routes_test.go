package handler

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestAssetPackageRoutes 验证导入导出路由不会被 /api/assets/{id} 通配吞掉
func TestAssetPackageRoutes(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/assets", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("list"))
	})
	mux.HandleFunc("GET /api/assets/export", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("export"))
	})
	mux.HandleFunc("GET /api/assets/import/template", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("template"))
	})
	mux.HandleFunc("GET /api/assets/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("detail"))
	})

	cases := []struct {
		path string
		want string
	}{
		{"/api/assets", "list"},
		{"/api/assets/export", "export"},
		{"/api/assets/import/template", "template"},
		{"/api/assets/12", "detail"},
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

// TestAssetImportTemplateEndpoint 模板端点应返回可下载的 ZIP 包
func TestAssetImportTemplateEndpoint(t *testing.T) {
	h := NewAssetHandler(nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/assets/import/template", h.downloadAssetImportTemplate)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/assets/import/template", nil)
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/zip" {
		t.Errorf("Content-Type 期望 application/zip，实际 %s", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd == "" {
		t.Error("缺少 Content-Disposition 响应头")
	}

	body := rec.Body.Bytes()
	if len(body) == 0 {
		t.Fatal("响应体为空")
	}
	if _, err := zip.NewReader(bytes.NewReader(body), int64(len(body))); err != nil {
		t.Fatalf("返回内容不是合法 ZIP: %v", err)
	}
}
