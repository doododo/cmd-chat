package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"

	"github.com/qijian.song/chat-im/internal/pkg/config"
)

// Client 客户端结构体
// 负责管理客户端连接和用户交互
// 包含连接对象、读取器和写入器
// 支持用户登录和消息发送功能
type Client struct {
	conn   net.Conn
	reader *bufio.Reader
	writer *bufio.Writer
}

// NewClient 创建新的客户端实例
// 参数: host - 服务器地址, port - 服务器端口
// 返回值: *Client - 客户端实例, error - 连接错误
// 功能: 建立TCP连接，初始化读写器
func NewClient(host, port string) (*Client, error) {
	address := net.JoinHostPort(host, port)
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, fmt.Errorf("连接服务器失败: %v", err)
	}

	return &Client{
		conn:   conn,
		reader: bufio.NewReader(conn),
		writer: bufio.NewWriter(conn),
	}, nil
}

// Close 关闭客户端连接
// 功能: 优雅关闭网络连接
// 确保资源正确释放
func (c *Client) Close() {
	if c.conn != nil {
		c.conn.Close()
	}
}

// login 用户登录功能
// 功能: 提示用户输入用户名和密码
// 支持重复尝试直到登录成功
// 返回: string - 登录成功的用户名，如果登录失败返回空字符串
func (c *Client) login() string {
	for {
		fmt.Print("请输入用户名: ")
		username, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		username = strings.TrimSpace(username)

		fmt.Print("请输入密码: ")
		password, _ := bufio.NewReader(os.Stdin).ReadString('\n')
		password = strings.TrimSpace(password)

		// 发送登录命令到服务器
		loginCmd := fmt.Sprintf("login %s %s\n", username, password)
		c.writer.WriteString(loginCmd)
		c.writer.Flush()

		// 读取服务器响应
		response, err := c.reader.ReadString('\n')
		if err != nil {
			fmt.Printf("读取服务器响应失败: %v\n", err)
			return ""
		}

		response = strings.TrimSpace(response)
		if strings.Contains(response, "登录成功") {
			fmt.Println("✅ 登录成功！")
			return username
		} else {
			fmt.Printf("❌ 登录失败: %s\n", response)
			fmt.Println("请重新输入用户名和密码\n")
		}
	}
}

// playNotificationSound 播放消息提示音
// 功能: 使用系统命令播放提示音
// 在macOS上使用afplay命令播放系统提示音
func playNotificationSound() {
	// 使用macOS系统提示音
	cmd := exec.Command("afplay", "/System/Library/Sounds/Ping.aiff")
	// 不等待命令完成，异步播放
	cmd.Start()
}

// startChat 开始聊天会话
// 功能: 启动消息发送和接收循环
// 支持用户输入消息并实时显示回复
// 支持群聊相关命令
// 参数: username - 当前登录的用户名
func (c *Client) startChat(username string) {
	fmt.Println("💬 开始聊天（输入 'quit' 退出，输入 '/' 查看可用命令）")

	// 启动消息接收协程
	go func() {
		for {
			message, err := c.reader.ReadString('\n')
			if err != nil {
				fmt.Printf("\n连接已断开: %v\n", err)
				os.Exit(0)
			}
			// 清除当前行，将光标移到行首
			fmt.Print("\r\033[K")
			// 打印接收到的消息，根据消息类型应用不同颜色
			if strings.Contains(message, "🔔") {
				// 系统消息显示为红色
				fmt.Printf("\033[31m%s\033[0m", message)
				// 播放提示音
				go playNotificationSound()
			} else if username != "" && strings.Contains(message, fmt.Sprintf("] %s:", username)) {
				// 自己的消息显示为绿色
				fmt.Printf("\033[32m%s\033[0m", message)
			} else {
				// 其他消息正常显示
				fmt.Print(message)
				// 播放提示音（其他用户的消息）
				go playNotificationSound()
			}
			// 重新显示输入提示符
			fmt.Print("💬 输入消息: ")
		}
	}()

	// 消息发送循环
	reader := bufio.NewReader(os.Stdin)
	for {
		// 显示输入提示符
		fmt.Print("💬 输入消息: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "quit" {
			fmt.Println("👋 再见！")
			return
		}

		// 清除当前行，将光标移到行首
		fmt.Print("\r\033[K")

		// 处理命令
		if input == "/" {
			// 显示可用命令
			fmt.Println("\n📋 可用命令列表:")
			fmt.Println("/createGroup - 创建群聊")
			fmt.Println("/groups - 查看当前群聊列表")
			fmt.Println("/joinGroup [群ID] - 加入群聊")
			fmt.Println("/exitGroup [群ID] - 退出群聊")
			fmt.Println()
		} else if strings.HasPrefix(input, "/createGroup") {
			// 创建群聊命令
			c.writer.WriteString(input + "\n")
			c.writer.Flush()
		} else if strings.HasPrefix(input, "/groups") {
			// 查看群聊列表命令
			c.writer.WriteString(input + "\n")
			c.writer.Flush()
		} else if strings.HasPrefix(input, "/joinGroup") {
			// 加入群聊命令
			c.writer.WriteString(input + "\n")
			c.writer.Flush()
		} else if strings.HasPrefix(input, "/exitGroup") {
			// 退出群聊命令
			c.writer.WriteString(input + "\n")
			c.writer.Flush()
		} else {
			// 发送普通消息
			c.writer.WriteString(input + "\n")
			c.writer.Flush()
		}
		// 重新显示输入提示符
		fmt.Print("💬 输入消息: ")
	}
}

// main 客户端主函数
// 功能: 程序入口点，初始化客户端并启动登录流程
// 参数处理和环境设置
func main() {
	// 加载配置文件
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("❌ 配置初始化失败: %v\n", err)
		os.Exit(1)
	}

	// 使用配置文件中的服务器配置
	host := cfg.ServerHost
	port := cfg.ServerPort

	fmt.Printf("🔗 正在连接到服务器 %s:%s...\n", host, port)

	// 创建客户端连接
	client, err := NewClient(host, port)
	if err != nil {
		fmt.Printf("❌ 连接失败: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	fmt.Println("✅ 连接服务器成功！")
	fmt.Println("\n🔐 请先登录系统")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 用户登录
	username := client.login()
	if username == "" {
		fmt.Println("❌ 登录失败，程序退出")
		os.Exit(1)
	}

	fmt.Println("\n🎉 欢迎使用多人群聊系统！")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 开始聊天
	client.startChat(username)
}
