package main

import (
	"bufio"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/qijian.song/chat-im/internal/chat"
	"github.com/qijian.song/chat-im/internal/pkg/config"
)

// flushOutput 刷新输出缓冲区
func flushOutput() {
	fmt.Println("[DEBUG] 刷新输出缓冲区")
	writer := bufio.NewWriter(os.Stdout)
	writer.Flush()
}

// main 服务器主程序入口
// 功能：初始化配置，创建并启动聊天服务器
// 支持优雅关闭和信号处理
func main() {
	// 强制刷新输出缓冲区
	os.Stdout.Sync()
	
	fmt.Println("🚀 开始启动聊天服务器...")
	fmt.Println("[DEBUG] main函数开始执行")
	flushOutput()
	
	// 再次强制刷新输出缓冲区
	os.Stdout.Sync()
	
	// 创建配置实例
	fmt.Println("📝 加载配置文件...")
	fmt.Println("[DEBUG] 即将调用config.LoadConfig()")
	flushOutput()
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("❌ 配置初始化失败: %v\n", err)
		fmt.Println("[DEBUG] 配置初始化失败，程序即将退出")
		flushOutput()
		os.Exit(1)
	}
	fmt.Printf("✅ 配置加载成功，服务器地址: %s:%s\n", cfg.ServerHost, cfg.ServerPort)
	fmt.Printf("📊 数据库路径: %s\n", cfg.DBPath)
	fmt.Printf("📝 日志路径: %s\n", cfg.LogPath)
	fmt.Println("[DEBUG] 配置加载成功")
	flushOutput()

	// 验证配置有效性
	fmt.Println("🔍 验证配置有效性...")
	if err := cfg.Validate(); err != nil {
		fmt.Printf("❌ 配置验证失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✅ 配置验证成功")

	// 创建聊天服务器实例
	fmt.Println("🏗️ 初始化聊天服务器...")
	fmt.Println("[DEBUG] 即将调用chat.NewChatServer()")
	flushOutput()
	server, err := chat.NewChatServer(cfg)
	if err != nil {
		fmt.Printf("❌ 服务器初始化失败: %v\n", err)
		fmt.Println("[DEBUG] 服务器初始化失败，程序即将退出")
		flushOutput()
		os.Exit(1)
	}
	fmt.Println("✅ 聊天服务器初始化成功")
	fmt.Println("[DEBUG] 聊天服务器初始化成功")
	flushOutput()

	// 设置信号处理，支持优雅关闭
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动服务器
	fmt.Println("🚀 启动聊天服务器...")
	go func() {
		if err := server.Start(); err != nil {
			fmt.Printf("❌ 服务器启动失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ 聊天服务器启动成功")
	}()

	fmt.Printf("✅ 聊天服务器已启动，监听地址: %s:%s\n", cfg.ServerHost, cfg.ServerPort)
	fmt.Println("📋 按 Ctrl+C 可优雅关闭服务器")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

	// 等待关闭信号
	<-sigChan
	fmt.Println("\n🛑 接收到关闭信号，正在优雅关闭服务器...")

	// 优雅关闭服务器
	server.Shutdown()
	fmt.Println("👋 服务器已关闭，再见！")
}
