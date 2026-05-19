package config

import (
	"fmt"
	"os"

	"github.com/BurntSushi/toml"
)

// Config 全局配置
type Config struct {
	Feishu FeishuConfig `toml:"feishu"`
	Server ServerConfig `toml:"server"`
}

// FeishuConfig 飞书应用配置
type FeishuConfig struct {
	AppID             string `toml:"app_id"`
	AppSecret         string `toml:"app_secret"`
	VerificationToken string `toml:"verification_token"`
	EncryptKey        string `toml:"encrypt_key"`
}

// ServerConfig HTTP 服务配置
type ServerConfig struct {
	Host string `toml:"host"`
	Port int    `toml:"port"`
}

// Load 从文件加载配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config file: %w", err)
	}

	// 校验必填项
	if cfg.Feishu.AppID == "" {
		return nil, fmt.Errorf("feishu.app_id is required")
	}
	if cfg.Feishu.AppSecret == "" {
		return nil, fmt.Errorf("feishu.app_secret is required")
	}

	// 默认值
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}

	return &cfg, nil
}
