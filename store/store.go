package store

import "sync"

// User 是核心的数据模型。
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// MemoryStore 是内存版的数据存储实现
type MemoryStore struct {
	mu     sync.RWMutex
	users  map[int]User
	nextID int
}

// NewMemoryStore 初始化并返回一个MemoryStore
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		users:  make(map[int]User),
		nextID: 1,
	}
}

// Create 新建一个用户并返回
func (s *MemoryStore) Create(name, email string) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := User{
		ID:    s.nextID,
		Name:  name,
		Email: email,
	}
	s.users[s.nextID] = user
	s.nextID++
	return user
}

// GetByID 根据 ID 查找用户, ok表示是否存在
func (s *MemoryStore) GetByID(id int) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	return user, ok
}

func (s *MemoryStore) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}

	delete(s.users, id)
	return true
}
