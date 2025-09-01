package command

import (
	"bufio"
	"strings"

	"github.com/qijian.song/chat-im/internal/interfaces"
	"github.com/qijian.song/chat-im/internal/models"
)

// CommandHandler 命令处理器结构
type CommandHandler struct {
	chatServer interfaces.ServerInterface
}

// NewCommandHandler 创建新的命令处理器
func NewCommandHandler(server interfaces.ServerInterface) *CommandHandler {
	return &CommandHandler{
		chatServer: server,
	}
}

// ProcessCommand 处理命令
func (h *CommandHandler) ProcessCommand(command string, currentUser *models.User, writer *bufio.Writer) bool {
	// 检查是否是命令（以/开头）
	if !strings.HasPrefix(command, "/") {
		return false // 不是命令，返回false让主处理逻辑继续处理
	}

	// 去掉开头的/
	cmd := strings.TrimPrefix(command, "/")

	// 分割命令和参数
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		return false
	}

	// 根据命令类型处理
	switch parts[0] {
	case "addUser":
		return HandleAddUser(parts, currentUser, h.chatServer, writer)
	case "help":
		return h.handleHelp(writer)
	// 可以添加更多命令
	default:
		writer.WriteString("❌ 未知命令，输入 /help 查看帮助\n")
		writer.Flush()
		return true
	}
}

// handleHelp 处理帮助命令
func (h *CommandHandler) handleHelp(writer *bufio.Writer) bool {
	helpText := `📋 可用命令列表:
/addUser 用户名 密码  - 添加新用户
/help                  - 显示帮助信息
`
	writer.WriteString(helpText)
	writer.Flush()
	return true
}
