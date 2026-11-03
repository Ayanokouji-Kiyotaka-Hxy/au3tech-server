package handler

import (
	"encoding/json"
	"goserver/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// setupTest 在每个测试用例前重置全局状态
func setupTest() (*http.ServeMux, *store.MemoryStore) {
	// 重置全局变量，避免测试之间互相污染
	s := store.NewMemoryStore()

	mux := http.NewServeMux()
	Register(mux, s)
	return mux, s
}

func TestCreateUser(t *testing.T) {
	mux, _ := setupTest()

	// 准备假的请求体
	body := `{"name":"Alice","email":"alice@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	// 准备响应记录器
	rec := httptest.NewRecorder()

	// 调用 mux（走真实的路由匹配）
	mux.ServeHTTP(rec, req)

	// 1. 断言状态码
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	// 2. 断言 Location 头
	location := rec.Header().Get("Location")
	if location != "/api/users/1" {
		t.Fatalf("expected Location header to be /api/users/1, got %s", location)
	}

	// 3. 断言响应体内容
	var got store.User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.Name != "Alice" || got.Email != "alice@example.com" {
		t.Fatalf("unexpected user: %+v", got)
	}
}

func TestCreateUserValidation(t *testing.T) {
	mux, _ := setupTest()

	body := `{"name":"Bob","email":"invalid-email"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}
}

func TestGetUser(t *testing.T) {
	mux, s := setupTest()

	s.Create("Charlie", "charlie@example.com")

	// 准备 GET 请求
	req := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	// 断言状态码
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	// 断言响应体
	var got store.User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.ID != 1 || got.Name != "Charlie" {
		t.Fatalf("unexpected user: %+v", got)
	}

}

func TestDeleteUser(t *testing.T) {
	mux, s := setupTest()

	s.Create("Alice", "alice@example.com")

	// 1.删除存在的用户
	req := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}

	if _, ok := s.GetByID(1); ok {
		t.Fatalf("user was not deleted from store")
	}

	req2 := httptest.NewRequest(http.MethodDelete, "/api/user/1", nil)
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec2.Code)
	}
}
