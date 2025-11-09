package conn

import (
	"context"
	"errors"
	"fmt"
	"gobase/internal/entity"
	"time"

	"gobase/internal/config"
	"gobase/pkg/logger"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var (
	DB *gorm.DB
)

func InitDB(cfg config.DB) error {
	var err error
	if cfg.Driver == "" {
		cfg.Driver = "sqlite"
	}
	zapLogger := &ZapLogger{
		LogLevel:      gormlogger.LogLevel(cfg.LogLevel),
		SlowThreshold: cfg.SlowThreshold,
	}
	switch cfg.Driver {
	case "sqlite":
		DB, err = gorm.Open(sqlite.Open(cfg.DSN), &gorm.Config{
			Logger: zapLogger,
		})
	case "postgres":
		DB, err = gorm.Open(postgres.Open(cfg.DSN), &gorm.Config{
			Logger: zapLogger,
		})
	default:
		return errors.New("unsupported DB driver")
	}
	if err != nil {
		return fmt.Errorf("open DB failed: %w", err)
	}

	sqlDB, err := DB.DB()
	if err != nil {
		return fmt.Errorf("get DB connection failed: %w", err)
	}

	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err = sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("db ping failed: %w", err)
	}

	logger.Sugar.Info("DB connected")
	return nil
}

func CloseDB() error {
	if DB != nil {
		sqlDB, err := DB.DB()
		if err != nil {
			return fmt.Errorf("get DB connection failed: %w", err)
		}
		return sqlDB.Close()
	}
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func InitDemo() {
	session := DB.Session(&gorm.Session{Logger: DB.Logger.LogMode(gormlogger.Silent)})
	_ = session.AutoMigrate(&entity.Demo{})
	session.Omit("CreatedAt").Save(&entity.Demo{
		ID:   1,
		Name: "demo",
	})
}

type ZapLogger struct {
	LogLevel      gormlogger.LogLevel
	SlowThreshold time.Duration
}

// LogMode 设置日志级别
func (z *ZapLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newLogger := *z
	newLogger.LogLevel = level
	return &newLogger
}

// extractContextFields 从上下文中提取有用的字段用于日志
func (z *ZapLogger) extractContextFields(ctx context.Context) []interface{} {
	fields := make([]interface{}, 0)

	// 提取请求ID
	if reqID := ctx.Value("request_id"); reqID != nil {
		fields = append(fields, "request_id", reqID)
	}

	// 提取用户ID
	if userID := ctx.Value("user_id"); userID != nil {
		fields = append(fields, "user_id", userID)
	}

	// 提取追踪ID
	if traceID := ctx.Value("trace_id"); traceID != nil {
		fields = append(fields, "trace_id", traceID)
	}

	return fields
}

// Info 记录Info级别日志
func (z *ZapLogger) Info(ctx context.Context, msg string, data ...interface{}) {
	if z.LogLevel >= gormlogger.Info {
		fields := z.extractContextFields(ctx)
		if len(data) > 0 {
			logger.Sugar.Infow(fmt.Sprintf(msg, data...), fields...)
		} else {
			logger.Sugar.Infow(msg, fields...)
		}
	}
}

// Warn 记录Warn级别日志
func (z *ZapLogger) Warn(ctx context.Context, msg string, data ...interface{}) {
	if z.LogLevel >= gormlogger.Warn {
		fields := z.extractContextFields(ctx)
		if len(data) > 0 {
			logger.Sugar.Warnw(fmt.Sprintf(msg, data...), fields...)
		} else {
			logger.Sugar.Warnw(msg, fields...)
		}
	}
}

// Error 记录Error级别日志
func (z *ZapLogger) Error(ctx context.Context, msg string, data ...interface{}) {
	if z.LogLevel >= gormlogger.Error {
		fields := z.extractContextFields(ctx)
		if len(data) > 0 {
			logger.Sugar.Errorw(fmt.Sprintf(msg, data...), fields...)
		} else {
			logger.Sugar.Errorw(msg, fields...)
		}
	}
}

// formatDuration 格式化持续时间，减少内存分配
func (z *ZapLogger) formatDuration(d time.Duration) string {
	ms := float64(d.Nanoseconds()) / 1e6
	return fmt.Sprintf("%.3fms", ms)
}

// Trace 记录SQL执行轨迹
func (z *ZapLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	if z.LogLevel <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	elapsedStr := z.formatDuration(elapsed)

	// 获取SQL和受影响的行数
	sql, rows := fc()

	// 提取上下文字段
	fields := z.extractContextFields(ctx)
	fields = append(fields, "duration", elapsedStr, "sql", sql)

	switch {
	case err != nil && z.LogLevel >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		fields = append(fields, "error", err)
		if rows >= 0 {
			fields = append(fields, "rows", rows)
		} else {
			fields = append(fields, "rows", "-")
		}
		logger.Sugar.Errorw("SQL Error", fields...)

	case elapsed > z.SlowThreshold && z.LogLevel >= gormlogger.Warn:
		if rows >= 0 {
			fields = append(fields, "rows", rows)
		} else {
			fields = append(fields, "rows", "-")
		}
		fields = append(fields, "threshold", z.SlowThreshold.String())
		logger.Sugar.Warnw("Slow SQL Query", fields...)

	case z.LogLevel >= gormlogger.Info:
		if rows >= 0 {
			fields = append(fields, "rows", rows)
		} else {
			fields = append(fields, "rows", "-")
		}
		logger.Sugar.Infow("SQL Query", fields...)
	}
}
