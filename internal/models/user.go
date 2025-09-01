package models

import (
	"time"
)

// User 用户结构体
type User struct {
	ID        int         `json:"id"`
	Username  string      `json:"username"`
	Password  string      `json:"password"`
	CreatedAt time.Time   `json:"created_at"`
	LastLogin *time.Time  `json:"last_login"`
	Conn      interface{} `json:"-"` // 连接对象，不进行JSON序列化
}

// GetUsername 获取用户名
func (u *User) GetUsername() string {
	return u.Username
}

// GetConn 获取连接对象
func (u *User) GetConn() interface{} {
	return u.Conn
}