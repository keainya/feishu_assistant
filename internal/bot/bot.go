package bot

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	lark "github.com/larksuite/oapi-sdk-go/v3"
	"github.com/larksuite/oapi-sdk-go/v3/ws"

	"github.com/keainya/feishu_assistant/config"
	"github.com/keainya/feishu_assistant/internal/feishu"
	"github.com/keainya/feishu_assistant/internal/handler"
)

// Bot 飞书机器人（WebSocket 长连接模式）
type Bot struct {
	cfg    *config.Config
	client *feishu.Client
}

// New 创建机器人实例
func New(cfg *config.Config) *Bot {
	return &Bot{
		cfg:    cfg,
		client: feishu.NewClient(cfg.Feishu.AppID, cfg.Feishu.AppSecret),
	}
}

// Run 启动机器人（WebSocket 长连接，会阻塞直到收到终止信号）
func (b *Bot) Run() error {
	appID := b.cfg.Feishu.AppID
	appSecret := b.cfg.Feishu.AppSecret

	// 1. 创建消息处理器（需要 API client 来回复消息）
	msgHandler := handler.NewMessageHandler(b.client)

	// 2. 创建事件分发器并注册消息接收事件
	dispatcher := feishu.NewDispatcher()
	feishu.RegisterMessageHandler(dispatcher, msgHandler.Handle)

	// 3. 创建 WebSocket 客户端
	wsClient := ws.NewClient(appID, appSecret,
		ws.WithEventHandler(dispatcher),
		ws.WithDomain(lark.FeishuBaseUrl),
		// 可选配置:
		// ws.WithLogLevel(larkcore.LogLevelInfo),
		// ws.WithAutoReconnect(false),       // 关闭自动重连
		// ws.WithDomain("https://open.larksuite.com"), // 国际版用此域名
	)

	fmt.Println("[Bot] 飞书助手启动中...")
	fmt.Printf("[Bot] App ID: %s\n", appID)

	// 4. WebSocket 连接放到 goroutine，用 channel 接收错误
	errCh := make(chan error, 1)
	go func() {
		errCh <- wsClient.Start(context.Background())
	}()

	// 5. 等待退出信号或连接错误
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-quit:
		fmt.Printf("\n[Bot] 收到退出信号 (%v)，已安全退出\n", sig)
		return nil
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("websocket 连接失败: %w", err)
		}
		return nil
	}
}
