package config

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 全局应用配置。单一职责：加载与持有配置值。
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	Redis    RedisConfig    `mapstructure:"redis"`
	Log      LogConfig      `mapstructure:"log"`
	PDF      PDFConfig      `mapstructure:"pdf"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"` // dev / prod
}

type ServerConfig struct {
	Port         int `mapstructure:"port"`
	ReadTimeout  int `mapstructure:"read_timeout"`
	WriteTimeout int `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
	Driver string `mapstructure:"driver"` // sqlite
	DSN    string `mapstructure:"dsn"`
}

type JWTConfig struct {
	Secret        string `mapstructure:"secret"`
	ExpireHours   int    `mapstructure:"expire_hours"`
	Issuer        string `mapstructure:"issuer"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type LogConfig struct {
	Level  string `mapstructure:"level"`
	Output string `mapstructure:"output"` // stdout / file
}

// PDFConfig PDF 导出配置（复盘报告）。FontPath 指向 CJK TrueType 字体(.ttf)，
// 留空则按系统常见路径搜索；都未找到则回退内嵌 ASCII 字体（中文会显示为 tofu）。
type PDFConfig struct {
	FontPath string `mapstructure:"font_path"`
}

// Load 从默认值与环境加载配置。
func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// 默认值
	viper.SetDefault("app.name", "OKR Progress Platform")
	viper.SetDefault("app.env", "dev")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("database.driver", "sqlite")
	viper.SetDefault("database.dsn", "./data/okr.db")
	viper.SetDefault("jwt.secret", "change-me-in-production")
	viper.SetDefault("jwt.expire_hours", 24)
	viper.SetDefault("jwt.issuer", "okr-platform")
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.output", "stdout")
	viper.SetDefault("pdf.font_path", "")

	// 环境变量覆盖（OKR_ 前缀），如 OKR_JWT_SECRET
	viper.SetEnvPrefix("okr")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		// 配置文件可选：缺失时用默认值继续
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config: %w", err)
		}
	}

	var c Config
	if err := viper.Unmarshal(&c); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	return &c, nil
}
