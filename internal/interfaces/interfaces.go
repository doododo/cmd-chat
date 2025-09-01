package interfaces

// ServerInterface 服务器接口
type ServerInterface interface {
	GetDB() interface{}
}

// UserInterface 用户接口
type UserInterface interface {
	GetUsername() string
	GetConn() interface{}
}