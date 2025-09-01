package database

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DatabaseManager 数据库管理器
type DatabaseManager struct {
	db *sql.DB
}

// NewDatabaseManager 创建新的数据库管理器
func NewDatabaseManager(dbPath string) (*DatabaseManager, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %v", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %v", err)
	}

	manager := &DatabaseManager{db: db}
	if err := manager.createTables(); err != nil {
		return nil, fmt.Errorf("创建表失败: %v", err)
	}

	return manager, nil
}

// createTables 创建数据库表
func (dm *DatabaseManager) createTables() error {
	// 用户表
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		last_login DATETIME
	);
	`

	// 消息表
	messageTable := `
	CREATE TABLE IF NOT EXISTS messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sender_id INTEGER NOT NULL,
		message TEXT NOT NULL,
		message_type TEXT DEFAULT 'text',
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (sender_id) REFERENCES users(id)
	);
	`

	tables := []string{userTable, messageTable}
	for _, table := range tables {
		if _, err := dm.db.Exec(table); err != nil {
			return fmt.Errorf("创建表失败: %v", err)
		}
	}

	return nil
}

// Close 关闭数据库连接
func (dm *DatabaseManager) Close() error {
	if dm.db != nil {
		return dm.db.Close()
	}
	return nil
}

// DBUser 数据库用户结构体
type DBUser struct {
	ID        int        `json:"id"`
	Username  string     `json:"username"`
	Password  string     `json:"password"`
	CreatedAt time.Time  `json:"created_at"`
	LastLogin *time.Time `json:"last_login"` // 使用指针类型处理NULL值
}

// DBGroup 数据库群组结构体
type DBGroup struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	CreatorID int       `json:"creator_id"`
	CreatedAt time.Time `json:"created_at"`
}

// DBMessage 数据库消息结构体
type DBMessage struct {
	ID          int       `json:"id"`
	SenderID    int       `json:"sender_id"`
	Message     string    `json:"message"`
	MessageType string    `json:"message_type"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateUser 创建新用户
func (dm *DatabaseManager) CreateUser(username, password string) error {
	query := `INSERT INTO users (username, password) VALUES (?, ?)`
	_, err := dm.db.Exec(query, username, password)
	return err
}

// GetUserByUsername 根据用户名获取用户
func (dm *DatabaseManager) GetUserByUsername(username string) (*DBUser, error) {
	query := `SELECT id, username, password, created_at, last_login FROM users WHERE username = ?`
	row := dm.db.QueryRow(query, username)

	var user DBUser
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.LastLogin)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

// UpdateUserLastLogin 更新用户最后登录时间
func (dm *DatabaseManager) UpdateUserLastLogin(userID int) error {
	query := `UPDATE users SET last_login = ? WHERE id = ?`
	_, err := dm.db.Exec(query, time.Now(), userID)
	return err
}

// SaveMessage 保存消息
func (dm *DatabaseManager) SaveMessage(senderID int, groupID *int, message, messageType string) error {
	query := `INSERT INTO messages (sender_id, message, message_type) VALUES (?, ?, ?)`
	_, err := dm.db.Exec(query, senderID, message, messageType)
	return err
}

// GetUserByID 根据ID获取用户
func (dm *DatabaseManager) GetUserByID(userID int) (*DBUser, error) {
	query := `SELECT id, username, password, created_at, last_login FROM users WHERE id = ?`
	row := dm.db.QueryRow(query, userID)

	var user DBUser
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.LastLogin)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

// GetUsers 获取所有用户
func (dm *DatabaseManager) GetUsers() ([]DBUser, error) {
	query := `SELECT id, username, password, created_at, last_login FROM users ORDER BY created_at DESC`
	rows, err := dm.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []DBUser
	for rows.Next() {
		var user DBUser
		if err := rows.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt, &user.LastLogin); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
