package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config 应用配置结构体
type Config struct {
	// 服务器配置
	ServerPort string
	ServerHost string

	// 数据库配置
	DBPath string

	// 加密配置
	EncryptionKey string

	// 日志配置
	LogLevel string
	LogFile  string
	LogRetentionDays int

	// 服务器限制
	MaxClients       int
	MaxMessageLength int

	// 超时配置
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 尝试加载配置文件
	configPath := "configs/.env"
	fmt.Printf("尝试加载配置文件: %s\n", configPath)
	
	// 检查配置文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Printf("配置文件不存在: %s\n", configPath)
		fmt.Println("未找到.env文件，使用默认配置")
	} else {
		// 加载配置文件
		fmt.Printf("加载配置文件: %s\n", configPath)
		if err := godotenv.Load(configPath); err != nil {
			fmt.Printf("加载配置文件失败: %v\n", err)
			fmt.Println("使用默认配置")
		} else {
			fmt.Printf("成功加载配置文件: %s\n", configPath)
		}
	}

	// 获取数据库路径
	dbPath := getEnvDefault("DB_PATH", "chat-im.db")
	fmt.Printf("数据库路径: %s\n", dbPath)
	
	// 获取日志文件路径
	logFile := getEnvDefault("LOG_FILE", "chat-im.log")
	fmt.Printf("日志文件路径: %s\n", logFile)

	config := &Config{
		ServerPort:       getEnvDefault("SERVER_PORT", "8080"),
		ServerHost:       getEnvDefault("SERVER_HOST", "localhost"),
		DBPath:           dbPath,
		EncryptionKey:    getEnvDefault("ENCRYPTION_KEY", "chat-im-default-encryption-key-32bytes!"),
		LogLevel:         getEnvDefault("LOG_LEVEL", "info"),
		LogFile:          logFile,
		LogRetentionDays: getEnvIntDefault("LOG_RETENTION_DAYS", 7),
		MaxClients:       getEnvIntDefault("MAX_CLIENTS", 50),
		MaxMessageLength: getEnvIntDefault("MAX_MESSAGE_LENGTH", 1000),
		ReadTimeout:      getEnvDurationDefault("READ_TIMEOUT", 30*time.Second),
		WriteTimeout:     getEnvDurationDefault("WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:      getEnvDurationDefault("IDLE_TIMEOUT", 300*time.Second),
	}

	fmt.Printf("配置加载完成，服务器地址: %s:%s\n", config.ServerHost, config.ServerPort)
	return config, nil
}

// getEnvDefault 获取环境变量，如果不存在则返回默认值
func getEnvDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvIntDefault 获取整数环境变量
func getEnvIntDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvDurationDefault 获取时间间隔环境变量
func getEnvDurationDefault(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// Validate 验证配置有效性
func (c *Config) Validate() error {
	if c.ServerPort == "" {
		return fmt.Errorf("服务器端口不能为空")
	}
	if c.DBPath == "" {
		return fmt.Errorf("数据库路径不能为空")
	}
	if len(c.EncryptionKey) < 16 {
		return fmt.Errorf("加密密钥长度至少为16位")
	}
	if c.MaxClients <= 0 {
		return fmt.Errorf("最大客户端数必须大于0")
	}
	return nil
}
