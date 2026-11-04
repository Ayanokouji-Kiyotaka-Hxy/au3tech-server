package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"goserver/store"
)

// mockStore 是用于测试的内存模拟实现
type mockStore struct {
	users map[int]store.User
}

func newMockStore() *mockStore {
	return &mockStore{users: make(map[int]store.User)}
}

func (m *mockStore) Create(name, email string) (store.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return store.User{}, store.ErrDuplicate
		}
	}
	u := store.User{ID: len(m.users) + 1, Name: name, Email: email}
	m.users[u.ID] = u
	return u, nil
}

func (m *mockStore) GetByID(id int) (store.User, error) {
	u, ok := m.users[id]
	if !ok {
		return store.User{}, store.ErrNotFound
	}
	return u, nil
}

func (m *mockStore) Delete(id int) (bool, error) {
	if _, ok := m.users[id]; ok {
		delete(m.users, id)
		return true, nil
	}
	return false, nil
}

// setupTest 用 mockStore 初始化 mux
func setupTest() *http.ServeMux {
	s := newMockStore()
	mux := http.NewServeMux()
	Register(mux, s)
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
