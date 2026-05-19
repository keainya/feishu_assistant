package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/keainya/feishu_assistant/config"
	"github.com/keainya/feishu_assistant/internal/bot"
)

func main() {
	configPath := flag.String("config", "config.toml", "配置文件路径")
	flag.Parse()

	// 加载配置
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		fmt.Fprintln(os.Stderr, "提示: 复制 config.toml.example 为 config.toml 并填入飞书应用凭证")
		os.Exit(1)
	}

	// 启动机器人
	b := bot.New(cfg)
	if err := b.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "启动失败: %v\n", err)
		os.Exit(1)
	}
}
