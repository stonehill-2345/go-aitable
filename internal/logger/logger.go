package logger

import (
	"fmt"
	"log"
	"os"
	"time"

	jsoniter "github.com/json-iterator/go"
)

// DefaultLogger 默认日志实现
type DefaultLogger struct {
	debug  bool
	logger *log.Logger
}

// NewDefaultLogger 创建默认日志实例
func NewDefaultLogger(debug bool) *DefaultLogger {
	return &DefaultLogger{
		debug:  debug,
		logger: log.New(os.Stdout, "[qywesmartsheet] ", log.LstdFlags),
	}
}

// Debug 调试日志
func (l *DefaultLogger) Debug(msg string, args ...any) {
	if l.debug {
		l.log("DEBUG", msg, args...)
	}
}

// Info 信息日志
func (l *DefaultLogger) Info(msg string, args ...any) {
	l.log("INFO", msg, args...)
}

// Warn 警告日志
func (l *DefaultLogger) Warn(msg string, args ...any) {
	l.log("WARN", msg, args...)
}

// Error 错误日志
func (l *DefaultLogger) Error(msg string, args ...any) {
	l.log("ERROR", msg, args...)
}

// log 记录日志
func (l *DefaultLogger) log(level string, msg string, args ...any) {
	// 格式化消息,args 转json
	if len(args) > 0 {
		argsJson, err := jsoniter.MarshalToString(args)
		if err != nil {
			l.logger.Printf("%s %s %s", time.Now().Format("2006-01-02 15:04:05"), level, fmt.Sprintf(msg, args...))
			return
		}
		msg = fmt.Sprintf(msg, argsJson)
	}

	// 输出日志
	l.logger.Printf("%s %s %s", time.Now().Format("2006-01-02 15:04:05"), level, msg)
}
