package feishu

import (
	"context"
	"fmt"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	larkim "github.com/larksuite/oapi-sdk-go/v3/service/im/v1"
)

// Client 飞书 API 客户端封装
type Client struct {
	appID     string
	appSecret string
	lark      *lark.Client
}

// NewClient 创建飞书客户端
func NewClient(appID, appSecret string) *Client {
	client := lark.NewClient(appID, appSecret)
	return &Client{
		appID:     appID,
		appSecret: appSecret,
		lark:      client,
	}
}

// ReplyText 回复文本消息到指定会话
func (c *Client) ReplyText(ctx context.Context, msgID string, text string) error {
	req := larkim.NewReplyMessageReqBuilder().
		MessageId(msgID).
		Body(larkim.NewReplyMessageReqBodyBuilder().
			Content(fmt.Sprintf(`{"text":"%s"}`, escapeJSON(text))).
			MsgType(larkim.MsgTypeText).
			Build()).
		Build()

	resp, err := c.lark.Im.Message.Reply(ctx, req)
	if err != nil {
		return fmt.Errorf("reply message: %w", err)
	}
	if !resp.Success() {
		return fmt.Errorf("reply message failed, code: %d, msg: %s",
			resp.Code, resp.Msg)
	}
	return nil
}

// SendText 主动发送文本消息到指定聊天
func (c *Client) SendText(ctx context.Context, chatID, text string) (*larkim.CreateMessageRespData, error) {
	req := larkim.NewCreateMessageReqBuilder().
		ReceiveIdType("chat_id").
		Body(larkim.NewCreateMessageReqBodyBuilder().
			ReceiveId(chatID).
			Content(fmt.Sprintf(`{"text":"%s"}`, escapeJSON(text))).
			MsgType(larkim.MsgTypeText).
			Build()).
		Build()

	resp, err := c.lark.Im.Message.Create(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("send message: %w", err)
	}
	if !resp.Success() {
		return nil, fmt.Errorf("send message failed, code: %d, msg: %s",
			resp.Code, resp.Msg)
	}
	return resp.Data, nil
}

// GetMessage 获取消息内容
func (c *Client) GetMessage(ctx context.Context, msgID string) (*larkim.GetMessageRespData, error) {
	req := larkim.NewGetMessageReqBuilder().
		MessageId(msgID).
		Build()

	resp, err := c.lark.Im.Message.Get(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}
	if !resp.Success() {
		return nil, fmt.Errorf("get message failed, code: %d, msg: %s",
			resp.Code, resp.Msg)
	}
	return resp.Data, nil
}

// escapeJSON 转义 JSON 字符串中的特殊字符
func escapeJSON(s string) string {
	result := ""
	for _, ch := range s {
		switch ch {
		case '"':
			result += `\"`
		case '\\':
			result += `\\`
		case '\n':
			result += `\n`
		case '\r':
			result += `\r`
		case '\t':
			result += `\t`
		default:
			result += string(ch)
		}
	}
	return result
}
