package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"

	"github.com/keainya/feishu_assistant/internal/feishu"
)

// MessageHandler 消息处理器
type MessageHandler struct {
	client *feishu.Client
}

// NewMessageHandler 创建消息处理器
func NewMessageHandler(client *feishu.Client) *MessageHandler {
	return &MessageHandler{client: client}
}

// Handle 处理收到的消息事件（匹配飞书 SDK 回调签名）
func (h *MessageHandler) Handle(ctx context.Context, event *larkim.P2MessageReceiveV1) error {
	msg := feishu.ParseMessageEvent(event)
	if msg.MessageID == "" {
		return fmt.Errorf("empty message id")
	}

	fmt.Printf("[Handler] Processing message: id=%s, type=%s, chat=%s, user=%s\n",
		msg.MessageID, msg.MsgType, msg.ChatID, msg.UserID)

	// 解析消息文本内容
	text := extractText(msg.Content, msg.MsgType)

	fmt.Printf("[Handler] 解析到文本: %q\n", text)

	// 这里实现你的业务逻辑
	reply := processMessage(text)
	if reply == "" {
		fmt.Println("[Handler] 无需回复，跳过")
		return nil
	}

	fmt.Printf("[Handler] 准备回复: %q\n", reply)
	if err := h.client.ReplyText(ctx, msg.MessageID, reply); err != nil {
		fmt.Printf("[Handler] !!! 回复失败: %v\n", err)
		return err
	}
	fmt.Println("[Handler] 回复成功")
	return nil
}

// extractText 从消息内容中提取文本
func extractText(contentJSON string, msgType string) string {
	if msgType != "text" {
		return "" // 当前只处理文本消息
	}

	var msg struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal([]byte(contentJSON), &msg); err != nil {
		return ""
	}
	return strings.TrimSpace(msg.Text)
}

// processMessage 处理消息文本，返回回复内容
// 在这里实现你的自定义逻辑
func processMessage(text string) string {
	text = strings.ToLower(strings.TrimSpace(text))

	switch {
	case text == "ping":
		return "pong!"
	case text == "你好":
		return "你好！我是飞书助手，有什么可以帮你的？"
	case text == "help" || text == "帮助":
		return "可用命令:\n- ping: 测试连通性\n- 帮助/help: 显示帮助"
	default:
		return fmt.Sprintf("收到你的消息: %s", text)
	}
}
