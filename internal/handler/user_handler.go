package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"goserver/internal/store"
	"goserver/pkg/response"
)

// UserHandler 持有所有的依赖
type UserHandler struct {
	s store.Store // 依赖接口
}

func NewUserHandler(s store.Store) *UserHandler {
	return &UserHandler{s: s}
}

// CreateUserRequest  创建用户请求体。
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UpdateUserRequest 更新用户请求体
type UpdateUserRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}

// ListUsersResponse 列表查询响应体
type ListUsersResponse struct {
	Data  []store.User `json:"data"`
	Total int          `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
}

// Validate 返回所有校验错误，空切片表示通过。
func (r CreateUserRequest) Validate() []string {
	var errs []string
	if strings.TrimSpace(r.Name) == "" {
		errs = append(errs, "name is required")
	} else if len([]rune(r.Name)) > 100 {
		errs = append(errs, "name must be at most 100 characters")
	}
	if !strings.Contains(r.Email, "@") {
		errs = append(errs, "email is invalid")
	}

	return errs
}

// Register 注册路由, 将 store 传入
func (h *UserHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.healthz)
	mux.HandleFunc("GET /api/users/{id}", h.getUser)
	mux.HandleFunc("POST /api/users", h.createUser)
	mux.HandleFunc("DELETE /api/users/{id}", h.deleteUser)
	mux.HandleFunc("PUT /api/users/{id}", h.updateUser)
	mux.HandleFunc("GET /api/users", h.listUsers)
}

func (h *UserHandler) healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok\n"))
}

func (h *UserHandler) getUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id: must be an integer")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	// 调用 store 的方法
	user, err := h.s.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
		} else {
			slog.Error("failed to get user", "errors", err, "id", id)
			response.Error(w, http.StatusInternalServerError, "interval server error")
		}
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func (h *UserHandler) createUser(w http.ResponseWriter, r *http.Request) {
	// 限制 body 最大 1mb
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var req CreateUserRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // 严格模式
	if err := dec.Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}

		response.Error(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	// 业务校验
	if errs := req.Validate(); len(errs) > 0 {
		response.Error(w, http.StatusUnprocessableEntity, strings.Join(errs, "; "))
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	user, err := h.s.Create(ctx, req.Name, req.Email)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "email already exists")
			return
		}
		slog.Error("failed to create user", "error", err)
		response.Error(w, http.StatusInternalServerError, "failed to create user: "+err.Error())
		return
	}

	// Location 必须在写 header 前设置
	w.Header().Set("Location", "/api/users/"+strconv.Itoa(user.ID))
	response.JSON(w, http.StatusCreated, user)
}

func (h *UserHandler) deleteUser(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id: must be an integer")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	ok, err := h.s.Delete(ctx, id)
	if err != nil {
		slog.Error("failed to delete user", "error", err, "id", id)
		response.Error(w, http.StatusInternalServerError, "failed to delete user: "+err.Error())
		return
	}
	if !ok {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *UserHandler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id: must be an integer")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	existing, err := h.s.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
		} else {
			response.Error(w, http.StatusInternalServerError, "internale server error")
		}
		return
	}

	name := existing.Name
	if req.Name != nil {
		name = *req.Name
	}
	email := existing.Email
	if req.Email != nil {
		email = *req.Email
	}

	cr := CreateUserRequest{
		Name:  name,
		Email: email,
	}
	if errs := cr.Validate(); len(errs) > 0 {
		response.Error(w, http.StatusUnprocessableEntity, strings.Join(errs, "; "))
		return
	}

	updated, err := h.s.Update(ctx, id, name, email)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "email already exists")
			return
		}
		slog.Error("failed to update user", "error", err, "id", id)
		response.Error(w, http.StatusInternalServerError, "fail to update user")
		return
	}

	response.JSON(w, http.StatusOK, updated)
}

func (h *UserHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	// 解析 Query 参数
	query := r.URL.Query()
	pageStr := query.Get("page")
	sizeStr := query.Get("size")

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		page = 1
	}

	size, err := strconv.Atoi(sizeStr)
	if err != nil || size < 1 || size > 100 {
		size = 10
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	users, total, err := h.s.List(ctx, page, size)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "fail to list users")
		return
	}

	resp := ListUsersResponse{
		Data:  users,
		Total: total,
		Page:  page,
		Size:  size,
	}

	response.JSON(w, http.StatusOK, resp)
}
