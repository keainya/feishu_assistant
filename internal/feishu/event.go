package feishu

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/larksuite/oapi-sdk-go/v3/event/dispatcher"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

// MessageEvent 收消息事件结构（简化版）
type MessageEvent struct {
	MessageID  string
	ChatID     string
	ChatType   string
	UserID     string
	Content    string
	MsgType    string
	CreateTime string
}

// ParseMessageEvent 将 SDK 事件转为简化结构
func ParseMessageEvent(e *larkim.P2MessageReceiveV1) *MessageEvent {
	msg := &MessageEvent{}

	if e == nil || e.Event == nil || e.Event.Message == nil {
		return msg
	}

	m := e.Event.Message
	s := e.Event.Sender

	msg.MessageID = ptrStr(m.MessageId)
	msg.ChatID = ptrStr(m.ChatId)
	msg.ChatType = ptrStr(m.ChatType)
	msg.MsgType = ptrStr(m.MessageType)
	msg.CreateTime = ptrStr(m.CreateTime)

	if s != nil && s.SenderId != nil {
		msg.UserID = ptrStr(s.SenderId.OpenId)
	}

	if m.Content != nil {
		msg.Content = ptrStr(m.Content)
	}

	return msg
}

// NewDispatcher 创建事件分发器
// WebSocket 模式下不需要 verificationToken/encryptKey，传空字符串即可
func NewDispatcher() *dispatcher.EventDispatcher {
	return dispatcher.NewEventDispatcher("", "")
}

// RegisterMessageHandler 注册消息接收事件处理器
func RegisterMessageHandler(
	d *dispatcher.EventDispatcher,
	handler func(ctx context.Context, event *larkim.P2MessageReceiveV1) error,
) {
	d.OnP2MessageReceiveV1(handler)
}

// Debug 打印事件 DEBUG 信息
func Debug(v interface{}) {
	b, _ := json.MarshalIndent(v, "", "  ")
	fmt.Println("[Event DEBUG]:", string(b))
}

func ptrStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
