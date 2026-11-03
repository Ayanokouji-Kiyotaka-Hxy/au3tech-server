package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"goserver/response"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// User 是对外返回的用户结构
// json tag 控制序列化后的字段名
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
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

// 临时内存存储
var (
	users  = map[int]User{}
	nextID = 1
	mu     sync.RWMutex // 读写锁
)

// Register 注册路由
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /api/users/{id}", getUser)
	mux.HandleFunc("POST /api/users", createUser)
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("ok\n"))
}

func getUser(w http.ResponseWriter, r *http.Request) {
	// 取路径参数
	idStr := r.PathValue("id")

	// 转成 int, 失败返回 400
	id, err := strconv.Atoi(idStr)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "invalid id: must be an integer")
		return
	}

	// 获取读锁，允许并发读取
	mu.RLock()
	defer mu.RUnlock()

	user, ok := users[id]
	if !ok {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	response.JSON(w, http.StatusOK, user)
}

func createUser(w http.ResponseWriter, r *http.Request) {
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

	// 获取写锁
	mu.Lock()
	defer mu.Unlock()

	id := nextID
	nextID++
	user := User{ID: id, Name: req.Name, Email: req.Email}
	users[id] = user

	// Location 必须在写 header 前设置
	w.Header().Set("Location", fmt.Sprintf("/api/users/%d", id))
	response.JSON(w, http.StatusCreated, user)
}
