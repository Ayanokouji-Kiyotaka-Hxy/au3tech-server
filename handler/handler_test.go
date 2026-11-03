package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// setupTest 在每个测试用例前重置全局状态
func setupTest() *http.ServeMux {
	// 重置全局变量，避免测试之间互相污染
	users = map[int]User{}
	nextID = 1

	mux := http.NewServeMux()
	Register(mux)
	return mux
}

func TestCreateUser(t *testing.T) {
	mux := setupTest()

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
	var got User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.Name != "Alice" || got.Email != "alice@example.com" {
		t.Fatalf("unexpected user: %+v", got)
	}
}

func TestGetUser(t *testing.T) {
	mux := setupTest()

	users[42] = User{
		ID:    42,
		Name:  "Bob",
		Email: "bob@example.com",
	}

	// 准备 GET 请求
	req := httptest.NewRequest(http.MethodGet, "/api/users/42", nil)
	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	// 断言状态码
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	// 断言响应体
	var got User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}
	if got.ID != 42 || got.Name != "Bob" {
		t.Fatalf("unexpected user: %+v", got)
	}

}
