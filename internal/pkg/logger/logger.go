package logger

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

// Logger 自定义日志结构体
type Logger struct {
	infoLogger       *log.Logger
	warnLogger       *log.Logger
	errorLogger      *log.Logger
	file             *os.File
	logDir           string
	logLevel         string
	logRetentionDays int
	cancel           context.CancelFunc
}

// NewLogger 创建新的日志实例
func NewLogger(logPath, logLevel string, logRetentionDays int) (*Logger, error) {
	// 获取当前工作目录
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("获取当前工作目录失败: %v", err)
	}

	// 使用配置的logPath或默认的logs目录
	logDir := logPath
	if logDir == "" {
		logDir = filepath.Join(cwd, "logs")
	}

	// 创建日志目录
	if err = os.MkdirAll(logDir, 0755); err != nil {
		return nil, fmt.Errorf("创建日志目录失败: %v", err)
	}

	// 按日期创建日志文件名
	today := time.Now().Format("2006-01-02")
	logFileName := fmt.Sprintf("chat-im_%s.log", today)
	logFilePath := filepath.Join(logDir, logFileName)

	// 打开日志文件
	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("无法打开日志文件: %v", err)
	}

	// 设置日志格式
	logFormat := log.Ldate | log.Ltime | log.Lshortfile

	logger := &Logger{
		infoLogger:       log.New(file, "[INFO] ", logFormat),
		warnLogger:       log.New(file, "[WARN] ", logFormat),
		errorLogger:      log.New(file, "[ERROR] ", logFormat),
		file:             file,
		logDir:           logDir,
		logLevel:         logLevel,
		logRetentionDays: logRetentionDays,
	}

	// 同时输出到控制台和文件
	if logLevel == "debug" || logLevel == "info" {
		// 创建同时输出到文件和控制台的多写入器
		multiWriter := io.MultiWriter(file, os.Stdout)
		logger.infoLogger.SetOutput(multiWriter)
		logger.warnLogger.SetOutput(multiWriter)
		logger.errorLogger.SetOutput(multiWriter)
	}

	// 启动日志清理协程
	ctx, cancel := context.WithCancel(context.Background())
	// 不在这里调用defer cancel()，而是在Close方法中调用
	logger.cancel = cancel

	go logger.cleanOldLogs(ctx, 24*time.Hour)

	return logger, nil
}

// cleanOldLogs 清理过期的日志文件
func (l *Logger) cleanOldLogs(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// 启动时先清理一次
	l.doCleanOldLogs()

	for {
		select {
		case <-ticker.C:
			l.doCleanOldLogs()
		case <-ctx.Done():
			return
		}
	}
}

// doCleanOldLogs 执行清理过期日志文件的操作
func (l *Logger) doCleanOldLogs() {
	files, err := os.ReadDir(l.logDir)
	if err != nil {
		return
	}

	// 计算截止日期
	cutoff := time.Now().AddDate(0, 0, -l.logRetentionDays)

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		// 检查文件名是否匹配日志文件格式
		info, err := file.Info()
		if err != nil {
			continue
		}

		// 如果文件修改时间早于截止日期，则删除
		if info.ModTime().Before(cutoff) {
			filePath := filepath.Join(l.logDir, file.Name())
			os.Remove(filePath)
		}
	}
}

// rotateLogFile 检查并轮换日志文件
func (l *Logger) rotateLogFile() error {
	// 获取当前日志文件路径
	currentLogPath := l.file.Name()

	// 获取当前日期
	today := time.Now().Format("2006-01-02")

	// 从当前日志文件路径中提取基本名称
	baseName := filepath.Base(currentLogPath)

	// 检查文件名是否已包含今天的日期
	if !containsDate(baseName, today) {
		// 关闭当前日志文件
		if err := l.file.Close(); err != nil {
			return err
		}

		// 创建新的日志文件名
		newBaseName := fmt.Sprintf("%s_%s.log", getBaseLogName(baseName), today)
		newLogPath := filepath.Join(l.logDir, newBaseName)

		// 打开新的日志文件
		file, err := os.OpenFile(newLogPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("无法打开新的日志文件: %v", err)
		}

		// 更新日志文件引用
		l.file = file

		// 重新设置日志输出
		logFormat := log.Ldate | log.Ltime | log.Lshortfile
		multiWriter := io.MultiWriter(file, os.Stdout)
		l.infoLogger = log.New(multiWriter, "[INFO] ", logFormat)
		l.warnLogger = log.New(multiWriter, "[WARN] ", logFormat)
		l.errorLogger = log.New(multiWriter, "[ERROR] ", logFormat)
	}

	return nil
}

// containsDate 检查文件名是否包含指定日期
func containsDate(filename, date string) bool {
	return len(filename) > len(date) && filename[len(filename)-len(date)-4:len(filename)-4] == date
}

// getBaseLogName 从日志文件名中提取基本名称
func getBaseLogName(filename string) string {
	// 移除日期和扩展名
	if len(filename) > 15 && filename[len(filename)-15] == '_' {
		return filename[:len(filename)-15]
	}
	return filename
}

// Info 记录信息日志
func (l *Logger) Info(format string, v ...interface{}) {
	// 检查是否需要轮换日志文件
	l.rotateLogFile()
	l.infoLogger.Printf(format, v...)
}

// Warn 记录警告日志
func (l *Logger) Warn(format string, v ...interface{}) {
	// 检查是否需要轮换日志文件
	l.rotateLogFile()
	l.warnLogger.Printf(format, v...)
}

// Error 记录错误日志
func (l *Logger) Error(format string, v ...interface{}) {
	// 检查是否需要轮换日志文件
	l.rotateLogFile()
	l.errorLogger.Printf(format, v...)
}

// Close 关闭日志文件
func (l *Logger) Close() error {
	// 取消日志清理协程
	if l.cancel != nil {
		l.cancel()
	}
	
	// 关闭日志文件
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// LogMessage 记录聊天消息
func (l *Logger) LogMessage(from, content, group string) {
	// 检查是否需要轮换日志文件
	l.rotateLogFile()
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	if group != "" {
		l.infoLogger.Printf("[%s] [%s] %s: %s", timestamp, group, from, content)
	} else {
		l.infoLogger.Printf("[%s] [PRIVATE] %s: %s", timestamp, from, content)
	}
}

// LogUserAction 记录用户行为
func (l *Logger) LogUserAction(username, action, target string) {
	// 检查是否需要轮换日志文件
	l.rotateLogFile()
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	l.infoLogger.Printf("[%s] USER %s %s %s", timestamp, username, action, target)
}
