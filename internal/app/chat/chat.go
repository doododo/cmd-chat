package chat

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/qijian.song/chat-im/internal/pkg/config"
	"github.com/qijian.song/chat-im/internal/pkg/crypto"
	"github.com/qijian.song/chat-im/internal/pkg/database"
	"github.com/qijian.song/chat-im/internal/pkg/logger"
)

// Message 定义聊天消息结构
type Message struct {
	From     string
	Content  string
	Time     time.Time
	IsSystem bool // 是否为系统消息
}

// User 用户结构
type User struct {
	Username string
	Password string
	Conn     net.Conn
}

// ChatServer 聊天服务器结构
type ChatServer struct {
	config    *config.Config
	logger    *logger.Logger
	clients   map[string]*User
	broadcast chan Message
	mutex     sync.RWMutex
	listener  net.Listener
	shutdown  chan struct{}
	crypto    *crypto.Crypto
	db        *database.DatabaseManager
}

// NewChatServer 创建新的聊天服务器
func NewChatServer(cfg *config.Config) (*ChatServer, error) {
	// 初始化加密
	fmt.Println("初始化加密...")
	crypt, err := crypto.NewCrypto(cfg.EncryptionKey)
	if err != nil {
		return nil, fmt.Errorf("创建加密实例失败: %v", err)
	}
	fmt.Println("加密初始化成功")

	// 初始化数据库
	fmt.Println("🔗 初始化数据库...")
	db, err := database.NewDatabaseManager(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("初始化数据库失败: %v", err)
	}
	fmt.Println("✅ 数据库初始化成功")

	// 初始化日志
	fmt.Printf("初始化日志，日志级别: %s，日志文件: %s，保留天数: %d\n", cfg.LogLevel, cfg.LogFile, cfg.LogRetentionDays)
	log, err := logger.NewLogger(cfg.LogFile, cfg.LogLevel, cfg.LogRetentionDays)
	if err != nil {
		return nil, fmt.Errorf("初始化日志失败: %v", err)
	}
	fmt.Println("日志初始化成功")

	server := &ChatServer{
		config:    cfg,
		logger:    log,
		clients:   make(map[string]*User),
		broadcast: make(chan Message, 100),
		shutdown:  make(chan struct{}),
		crypto:    crypt,
		db:        db,
	}
	
	// 初始化默认用户
	fmt.Println("👤 初始化默认用户...")
	defaultUsers := map[string]string{
		"宋其健": "123456",
		"路提":   "123456",
		"郝敬扬": "123456",
	}
	
	for username, password := range defaultUsers {
		// 检查用户是否存在
		user, err := server.db.GetUserByUsername(username)
		if err != nil {
			return nil, fmt.Errorf("检查用户失败: %v", err)
		}
		
		// 如果用户不存在，创建默认用户
		if user == nil {
			err = server.db.CreateUser(username, password)
			if err != nil {
				return nil, fmt.Errorf("创建用户 %s 失败: %v", username, err)
			}
			fmt.Printf("✅ 用户创建成功，用户名: %s，密码: %s\n", username, password)
		} else {
			fmt.Printf("✅ 用户 %s 已存在\n", username)
		}
	}

	return server, nil
}

// Start 启动聊天服务器
func (s *ChatServer) Start() error {
	addr := s.config.ServerHost + ":" + s.config.ServerPort
	if s.logger != nil {
		s.logger.Info("尝试启动服务器，监听地址: %s", addr)
	} else {
		fmt.Printf("尝试启动服务器，监听地址: %s\n", addr)
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("无法启动服务器: %v", err)
		} else {
			fmt.Printf("无法启动服务器: %v\n", err)
		}
		return fmt.Errorf("无法启动服务器: %v", err)
	}
	s.listener = listener

	if s.logger != nil {
		s.logger.Info("服务器监听成功，地址: %s", addr)
	} else {
		fmt.Printf("服务器监听成功，地址: %s\n", addr)
	}

	// 检查日志记录器是否初始化成功
	if s.logger == nil {
		fmt.Println("警告: 日志记录器未初始化")
	} else {
		s.logger.Info("聊天服务器已启动，监听地址: %s，最大连接数: %d", addr, s.config.MaxClients)
	}

	// 启动广播协程
	if s.logger != nil {
		s.logger.Info("启动广播协程...")
	} else {
		fmt.Println("启动广播协程...")
	}
	go s.handleBroadcast()

	if s.logger != nil {
		s.logger.Info("广播协程已启动")
	} else {
		fmt.Println("广播协程已启动")
	}

	if s.logger != nil {
		s.logger.Info("开始接受客户端连接...")
	} else {
		fmt.Println("开始接受客户端连接...")
	}

	for {
		select {
		case <-s.shutdown:
			if s.logger != nil {
				s.logger.Info("收到关闭信号，停止接受新连接")
			} else {
				fmt.Println("收到关闭信号，停止接受新连接")
			}
			return nil
		default:
			conn, err := listener.Accept()
			if err != nil {
				if s.logger != nil {
					s.logger.Error("接受连接失败: %v", err)
				} else {
					fmt.Printf("接受连接失败: %v\n", err)
				}
				continue
			}

			if s.logger != nil {
				s.logger.Info("接受新连接: %s", conn.RemoteAddr().String())
			} else {
				fmt.Printf("接受新连接: %s\n", conn.RemoteAddr().String())
			}

			go s.handleClient(conn)
		}
	}
}

// Shutdown 优雅关闭服务器
func (s *ChatServer) Shutdown() {
	close(s.shutdown)
	if s.listener != nil {
		s.listener.Close()
	}
	if s.logger != nil {
		s.logger.Close()
	}
	if s.db != nil {
		s.db.Close()
	}
}

// handleBroadcast 处理消息广播
func (s *ChatServer) handleBroadcast() {
	for msg := range s.broadcast {
		// 保存消息到数据库
		if !msg.IsSystem {
			// 获取发送者ID
			sender, err := s.db.GetUserByUsername(msg.From)
			if err == nil && sender != nil {
				// 保存消息到数据库，不设置群组ID
				err = s.db.SaveMessage(sender.ID, nil, msg.Content, "text")
				if err != nil {
					s.logger.Error("保存消息到数据库失败: %v", err)
				}
			}
		}

		s.mutex.RLock()

		// 将所有消息发送给所有在线客户端
		for _, client := range s.clients {
			if client != nil {
				// 系统消息格式不同
				if msg.IsSystem {
					client.Conn.Write([]byte(fmt.Sprintf("🔔 [%s] %s\n",
						msg.Time.Format("15:04:05"), msg.Content)))
				} else {
					client.Conn.Write([]byte(fmt.Sprintf("[%s] %s: %s\n",
						msg.Time.Format("15:04:05"), msg.From, msg.Content)))
				}
			}
		}

		s.mutex.RUnlock()
	}
}

// handleClient 处理客户端连接
func (s *ChatServer) handleClient(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)
	writer := bufio.NewWriter(conn)

	var currentUser *User

	// 处理客户端命令
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			// 用户断开连接，从在线列表中移除
			if currentUser != nil {
				s.mutex.Lock()
				delete(s.clients, currentUser.Username)
				s.mutex.Unlock()
			}
			return
		}

		message = strings.TrimSpace(message)
		if message == "" {
			continue
		}

		// 解析命令
		parts := strings.Fields(message)
		if len(parts) == 0 {
			continue
		}

		// 处理登录命令
		if parts[0] == "login" && len(parts) == 3 {
			username := parts[1]
			password := parts[2]

			// 验证用户
			user, err := s.db.GetUserByUsername(username)
			if err != nil || user == nil {
				writer.WriteString("❌ 用户不存在\n")
				writer.Flush()
				continue
			}

			if user.Password != password {
				writer.WriteString("❌ 密码错误\n")
				writer.Flush()
				continue
			}

			// 登录成功
			writer.WriteString("✅ 登录成功\n")
			writer.Flush()

			// 更新最后登录时间
			s.db.UpdateUserLastLogin(user.ID)

			// 将用户添加到在线列表
			s.mutex.Lock()
			currentUser = &User{
				Username: username,
				Conn:     conn,
			}
			s.clients[username] = currentUser
			s.mutex.Unlock()

			continue
		}

		// 未登录用户只能执行登录命令
		if currentUser == nil {
			writer.WriteString("❌ 请先登录系统\n")
			writer.Flush()
			continue
		}

		// 普通消息处理
		// 创建消息对象
		msg := Message{
			From:     currentUser.Username,
			Content:  message,
			Time:     time.Now(),
			IsSystem: false,
		}

		s.broadcast <- msg
	}
}
