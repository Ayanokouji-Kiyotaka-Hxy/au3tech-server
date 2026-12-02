package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"goserver/internal/middleware"
	"goserver/internal/model"
	"goserver/internal/service"
	"goserver/internal/store"
	"goserver/pkg/response"
)

// UserHandler 持有所有的依赖
type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/auth/register", h.register)
	mux.HandleFunc("POST /api/auth/login", h.login)
	mux.HandleFunc("GET /api/auth/me", middleware.RequireAuth(h.getMe))
	mux.HandleFunc("PUT /api/auth/password", middleware.RequireAuth(h.changeOwnPassword))

	mux.HandleFunc("GET /api/users", middleware.RequireAdmin(h.listUsers))
	mux.HandleFunc("POST /api/users", middleware.RequireAdmin(h.createUser))
	mux.HandleFunc("PUT /api/users/{id}", middleware.RequireAdmin(h.updateUser))
	mux.HandleFunc("PUT /api/users/{id}/password", middleware.RequireAdmin(h.resetPassword))
	mux.HandleFunc("DELETE /api/users/{id}", middleware.RequireAdmin(h.deleteUser))
}

func (h *UserHandler) register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	err := h.svc.Register(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, map[string]string{"message": "registered successfully"})
}

func (h *UserHandler) login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid body")
		return
	}
	token, err := h.svc.Login(r.Context(), &req)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *UserHandler) getMe(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "invalid session")
		return
	}

	user, err := h.svc.GetUserByID(r.Context(), userId)
	if err != nil {
		slog.Error("failed to get user profile", "error", err, "userId", userId)
		response.Error(w, http.StatusInternalServerError, "internale error")
		return
	}
	response.JSON(w, http.StatusOK, user)
}

// * 更新用户自己的密码
func (h *UserHandler) changeOwnPassword(w http.ResponseWriter, r *http.Request) {
	// 从中间件的 context 获取当前登录用户的 id
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "invalid seesion")
		return
	}

	var req model.ChangePasswordPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// 调用 service
	err := h.svc.ChangeOwnPassword(r.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}

		// 拦截业务报错（旧密码错、新密码太短等）
		errMsg := err.Error()
		if strings.Contains(errMsg, "password") {
			response.Error(w, http.StatusBadRequest, errMsg)
			return
		}

		slog.Error("failed to change password", "error", err, "userId", userID)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 修改成功，返回 204
	w.WriteHeader(http.StatusNoContent)
}

// ? 用户列表响应结构体
type ListUsersResponse struct {
	Data  []model.User `json:"data"`
	Total int          `json:"total"`
	Page  int          `json:"page"`
	Size  int          `json:"size"`
}

// * 获取用户列表
func (h *UserHandler) listUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	keyword := q.Get("keyword")
	page, _ := strconv.Atoi(q.Get("page"))
	size, _ := strconv.Atoi(q.Get("size"))
	sortBy := q.Get("sortBy")
	sortOrder := q.Get("sortOrder")

	users, total, err := h.svc.ListUsers(r.Context(), keyword, page, size, sortBy, sortOrder)
	if err != nil {
		slog.Error("failed to list users", "error", err)
		response.Error(w, http.StatusInternalServerError, "interval error")
		return
	}

	// 回显给前端实际的 page 和 size
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	response.JSON(w, http.StatusOK, ListUsersResponse{
		Data:  users,
		Total: total,
		Page:  page,
		Size:  size,
	})
}

// * 创建用户
func (h *UserHandler) createUser(w http.ResponseWriter, r *http.Request) {
	var req model.CreateUserPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	user, err := h.svc.CreateUser(r.Context(), &req)
	if err != nil {
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "email already exists")
			return
		}
		slog.Error("failed to create user", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusCreated, user)
}

// * 更新用户
func (h *UserHandler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var req model.UpdateUserPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	user, err := h.svc.UpdateUser(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}
		if errors.Is(err, store.ErrDuplicate) {
			response.Error(w, http.StatusConflict, "email already exists")
			return
		}
		slog.Error("failed to update user", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	response.JSON(w, http.StatusOK, user)
}

// * 更新用户密码
func (h *UserHandler) resetPassword(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))

	var req model.ResetPasswordPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	err := h.svc.ResetPassword(r.Context(), id, &req)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}
		slog.Error("failed to reset password", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	// 返回 204 No Content，因为前端定义的是 void
	w.WriteHeader(http.StatusNoContent)
}

// * 删除用户
func (h *UserHandler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id")
		return
	}

	err = h.svc.DeleteUser(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "user not found")
			return
		}
		slog.Error("failed to delete user", "error", err)
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
