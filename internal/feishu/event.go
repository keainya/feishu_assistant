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

	// Sender 在 P2MessageReceiveV1Data 层，不在 EventMessage 内
	if s != nil && s.SenderId != nil {
		msg.UserID = ptrStr(s.SenderId.OpenId)
	}

	if m.Content != nil {
		msg.Content = ptrStr(m.Content)
	}

	return msg
}

// CreateDispatcher 创建事件分发器并注册回调
// handler 签名需匹配 func(ctx, *larkim.P2MessageReceiveV1) error
func CreateDispatcher(
	verificationToken, encryptKey string,
	handler func(ctx context.Context, event *larkim.P2MessageReceiveV1) error,
) *dispatcher.EventDispatcher {
	eventDispatcher := dispatcher.NewEventDispatcher(verificationToken, encryptKey)

	// 注册接收消息 v1 事件
	eventDispatcher.OnP2MessageReceiveV1(handler)

	return eventDispatcher
}

// Debug 打印事件 DEBUG 信息（辅助排查）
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
