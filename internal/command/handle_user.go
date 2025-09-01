package command

import (
	"bufio"
	"fmt"

	"github.com/qijian.song/chat-im/internal/interfaces"
	"github.com/qijian.song/chat-im/internal/models"
	"github.com/qijian.song/chat-im/internal/pkg/database"
)

// HandleAddUser 处理添加用户命令
func HandleAddUser(parts []string, currentUser *models.User, serverInterface interfaces.ServerInterface, writer *bufio.Writer) bool {
	// 检查参数数量
	if len(parts) != 3 {
		writer.WriteString("❌ 命令格式错误，正确格式: /addUser 用户名 密码\n")
		writer.Flush()
		return true
	}

	username := parts[1]
	password := parts[2]

	// 检查用户是否已存在
	db := serverInterface.GetDB().(*database.DatabaseManager)
	user, err := db.GetUserByUsername(username)
	if err != nil {
		writer.WriteString(fmt.Sprintf("❌ 检查用户失败: %v\n", err))
		writer.Flush()
		return true
	}

	if user != nil {
		writer.WriteString("❌ 用户已存在\n")
		writer.Flush()
		return true
	}

	// 创建新用户
	err = db.CreateUser(username, password)
	if err != nil {
		writer.WriteString(fmt.Sprintf("❌ 创建用户失败: %v\n", err))
		writer.Flush()
		return true
	}

	writer.WriteString(fmt.Sprintf("✅ 用户 %s 创建成功\n", username))
	writer.Flush()
	return true
}
