package bot

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	larkevent "github.com/larksuite/oapi-sdk-go/v3/event"

	"github.com/keainya/feishu_assistant/config"
	"github.com/keainya/feishu_assistant/internal/feishu"
	"github.com/keainya/feishu_assistant/internal/handler"
)

// Bot 飞书机器人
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

// Run 启动机器人服务
func (b *Bot) Run() error {
	// 创建消息处理器
	msgHandler := handler.NewMessageHandler(b.client)

	// 创建事件分发器
	dispatcher := feishu.CreateDispatcher(
		b.cfg.Feishu.VerificationToken,
		b.cfg.Feishu.EncryptKey,
		msgHandler.Handle,
	)

	// 注册 HTTP 路由
	mux := http.NewServeMux()

	// 飞书事件回调端点
	mux.HandleFunc("/feishu/event", func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "read body failed", http.StatusBadRequest)
			return
		}

		eventReq := &larkevent.EventReq{
			Header:     r.Header,
			Body:       body,
			RequestURI: r.RequestURI,
		}

		eventResp := dispatcher.Handle(r.Context(), eventReq)

		// 将 EventResp 写回 ResponseWriter
		for key, values := range eventResp.Header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}
		w.WriteHeader(eventResp.StatusCode)
		w.Write(eventResp.Body)
	})

	// 健康检查
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	addr := fmt.Sprintf("%s:%d", b.cfg.Server.Host, b.cfg.Server.Port)
	server := &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	// 优雅关闭
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		fmt.Println("\n[Bot] Shutting down...")
		server.Shutdown(context.Background())
	}()

	fmt.Printf("[Bot] 飞书助手启动成功，监听地址: http://%s\n", addr)
	fmt.Printf("[Bot] 事件回调地址: http://%s/feishu/event\n", addr)
	fmt.Println("[Bot] 请在飞书开放平台配置事件订阅 URL")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server error: %w", err)
	}
	return nil
}
