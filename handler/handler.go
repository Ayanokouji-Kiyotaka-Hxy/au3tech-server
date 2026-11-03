package handler

import (
	"goserver/response"
	"net/http"
	"strconv"
)

// User 是对外返回的用户结构
// json tag 控制序列化后的字段名
type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Register 注册路由
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /api/users/{id}", getUser)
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

	response.JSON(w, http.StatusOK, User{ID: id, Name: "蔚蓝"})
}
