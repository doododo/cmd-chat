package models

import (
	"time"
)

// Message 消息结构体
type Message struct {
	From     string    `json:"from"`
	Content  string    `json:"content"`
	Time     time.Time `json:"time"`
	IsSystem bool      `json:"is_system"`
}