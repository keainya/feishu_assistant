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

	// 4. 监听终止信号，优雅退出
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		fmt.Println("\n[Bot] 收到退出信号，正在关闭...")
		cancel()
	}()

	fmt.Println("[Bot] 飞书助手启动中...")
	fmt.Printf("[Bot] App ID: %s\n", appID)
	fmt.Println("[Bot] 正在建立 WebSocket 长连接到飞书服务器...")

	// 5. 启动 WebSocket 连接（阻塞）
	if err := wsClient.Start(ctx); err != nil {
		return fmt.Errorf("websocket 连接失败: %w", err)
	}

	fmt.Println("[Bot] 已安全退出")
	return nil
}
