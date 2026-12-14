package store

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/mrwangjq/go-study-202661109/internal/model"
)

// Store 是一个并发安全的内存用户存储。
type Store struct {
	mu    sync.RWMutex
	users map[string]model.User
	next  atomic.Uint64
}

// NewUserStore 创建一个初始化好的内存存储。
func NewUserStore() *Store {
	return &Store{
		users: make(map[string]model.User),
	}
}

// Create 新增用户，ID 由原子计数器生成。
func (s *Store) Create(name, email string) model.User {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	user := model.User{
		ID:        fmt.Sprintf("user_%d", s.next.Add(1)),
		Name:      name,
		Email:     email,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.users[user.ID] = user

	return user
}

// Get 根据 ID 查询用户。
func (s *Store) Get(id string) (model.User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	return user, ok
}

// List 返回所有用户；空存储返回非 nil 的空切片，确保 JSON 编码为 []。
func (s *Store) List() []model.User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]model.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}

	return users
}

// Update 全量更新用户的基础信息。
func (s *Store) Update(id, name, email string) (model.User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	user, ok := s.users[id]
	if !ok {
		return model.User{}, false
	}

	user.Name = name
	user.Email = email
	user.UpdatedAt = time.Now().UTC()
	s.users[id] = user

	return user, true
}

// Delete 删除用户；ID 不存在时返回 false。
func (s *Store) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return false
	}

	delete(s.users, id)
	return true
}
