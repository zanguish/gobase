package config

import (
	"time"
)

type App struct {
	AppName   string `env:"APP_NAME" envDefault:"my-app"` // 应用名称
	AppPort   string `env:"APP_PORT" envDefault:"8080"`   // 应用端口
	GinMode   string `env:"GIN_MODE" envDefault:"debug"`  // GIN 模式
	ApiPrefix string `env:"API_PREFIX" envDefault:"/api"` // API 前缀
}

type Log struct {
	Level      string `env:"LOG_LEVEL" envDefault:"info"`     // 日志级别
	FileName   string `env:"LOG_FILE" envDefault:"app.log"`   // 日志文件名
	MaxSize    int    `env:"LOG_MAX_SIZE" envDefault:"100"`   // 每个日志文件最大尺寸(MB)
	MaxAge     int    `env:"LOG_MAX_AGE" envDefault:"30"`     // 保留旧文件的最大天数
	MaxBackups int    `env:"LOG_MAX_BACKUPS" envDefault:"10"` // 保留的最大旧文件数量
	Compress   bool   `env:"LOG_COMPRESS" envDefault:"true"`  // 是否压缩旧文件
}

type DB struct {
	Driver          string        `env:"DB_DRIVER" envDefault:"sqlite"`        // 数据库驱动
	DSN             string        `env:"DB_DSN" envDefault:"gobase.db"`        // 数据库连接字符串
	MaxIdleConns    int           `env:"DB_MAX_IDLE_CONNS" envDefault:"10"`    // 最大空闲连接数
	MaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS" envDefault:"100"`   // 最大打开连接数
	ConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME" envDefault:"1h"` // 连接最大生命周期
	LogLevel        int           `env:"DB_LOG_LEVEL" envDefault:"4"`          // 数据库日志级别
	SlowThreshold   time.Duration `env:"DB_SLOW_THRESHOLD" envDefault:"200ms"` // 慢查询阈值
}

type Config struct {
	App App // 应用配置
	DB  DB  // 数据库配置
	Log Log // 日志配置
}
