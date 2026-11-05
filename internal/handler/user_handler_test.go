package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"goserver/internal/store"
)

// mockStore 是用于测试的内存模拟实现
type mockStore struct {
	users map[int]store.User
}

func newMockStore() *mockStore {
	return &mockStore{users: make(map[int]store.User)}
}

func (m *mockStore) Create(ctx context.Context, name, email string) (store.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return store.User{}, store.ErrDuplicate
		}
	}
	u := store.User{ID: len(m.users) + 1, Name: name, Email: email}
	m.users[u.ID] = u
	return u, nil
}

func (m *mockStore) GetByID(ctx context.Context, id int) (store.User, error) {
	u, ok := m.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

func (m *mockStore) Delete(ctx context.Context, id int) (bool, error) {
	if _, ok := m.users[id]; ok {
		delete(m.users, id)
		return true, nil
	}
	return false, nil
}

func (m *mockStore) Update(ctx context.Context, id int, name, email string) (store.User, error) {
	u, ok := m.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	// 检查 email 是否和其他人冲突
	for otherID, otherU := range m.users {
		if otherID != id && otherU.Email == email {
			return store.User{}, store.ErrDuplicate
		}
	}
	u.Name = name
	u.Email = email
	m.users[id] = u
	return u, nil
}

func (m *mockStore) List(ctx context.Context, page, size int) ([]store.User, int, error) {
	all := make([]store.User, 0, len(m.users))
	for _, u := range m.users {
		all = append(all, u)
	}

	total := len(all)
	start := (page - 1) * size
	if start >= total {
		return []store.User{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}

	return all[start:end], total, nil
}

// setupTest 用 mockStore 初始化 mux
func setupTest() *http.ServeMux {
	s := newMockStore()
	mux := http.NewServeMux()
	handler := NewUserHandler(s)
	handler.Register(mux)
	return mux
}

func TestCreateUser(t *testing.T) {
	mux := setupTest()

	// 1. 第一次创建成功
	body := `{"name":"Alice","email":"alice@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}

	// 2. 第二次相同 email 创建，应返回 409
	req2 := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusConflict {
		t.Fatalf("expected status 409, got %d", rec2.Code)
	}
}

func TestGetUser(t *testing.T) {
	mux := setupTest()

	// 先创建一个
	body := `{"name":"Charlie","email":"charlie@example.com"}`
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)

	// 再 GET 出来
	req := httptest.NewRequest(http.MethodGet, "/api/users/1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var got store.User
	json.NewDecoder(rec.Body).Decode(&got)
	if got.Name != "Charlie" {
		t.Errorf("unexpected user: %+v", got)
	}
}

func TestDeleteUser(t *testing.T) {
	mux := setupTest()

	// 先创建一个
	body := `{"name":"Dave","email":"dave@example.com"}`
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	recCreate := httptest.NewRecorder()
	mux.ServeHTTP(recCreate, reqCreate)

	// 删除
	req := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status 204, got %d", rec.Code)
	}
}

func TestUpdateUser(t *testing.T) {
	mux := setupTest()

	// 1. 建一个初始用户
	body := `{"name":"Alice","email":"alice@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	// 2. 发一个只修改 name 的 PUT 请求（局部更新）
	updateBody := `{"name":"Alice Smith"}`
	req2 := httptest.NewRequest(http.MethodPut, "/api/users/1", strings.NewReader(updateBody))
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec2.Code)
	}

	var updated store.User
	json.NewDecoder(rec2.Body).Decode(&updated)
	if updated.Name != "Alice Smith" {
		t.Errorf("expected name to be 'Alice Smith', got '%s'", updated.Name)
	}
	if updated.Email != "alice@example.com" {
		t.Errorf("expected email to remain unchanged, got '%s'", updated.Email)
	}
}

// 新增测试用例
func TestListUsers(t *testing.T) {
	mux := setupTest()

	// 建两个用户
	body1 := `{"name":"User1","email":"u1@ex.com"}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body1))
	mux.ServeHTTP(httptest.NewRecorder(), req1)

	body2 := `{"name":"User2","email":"u2@ex.com"}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(body2))
	mux.ServeHTTP(httptest.NewRecorder(), req2)

	// 请求列表
	req := httptest.NewRequest(http.MethodGet, "/api/users?page=1&size=10", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var resp ListUsersResponse
	json.NewDecoder(rec.Body).Decode(&resp)

	if resp.Total != 2 {
		t.Errorf("expected total 2, got %d", resp.Total)
	}
	if len(resp.Data) != 2 {
		t.Errorf("expected 2 users in data, got %d", len(resp.Data))
	}
}
