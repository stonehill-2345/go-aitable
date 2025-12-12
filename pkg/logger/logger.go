package logger

import (
	"fmt"
	"log"
	"os"
	"time"

	jsoniter "github.com/json-iterator/go"
)

// Level 日志级别
type Level int

const (
	// DEBUG 调试级别
	DEBUG Level = iota
	// INFO 信息级别
	INFO
	// WARN 警告级别
	WARN
	// ERROR 错误级别
	ERROR
	// FATAL 致命级别
	FATAL
)

// String 日志级别转换为字符串
func (l Level) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARN:
		return "WARN"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// DefaultLogger 默认日志实现
type DefaultLogger struct {
	level  Level
	logger *log.Logger
}

// NewDefaultLogger 创建默认日志实例
func NewDefaultLogger(level ...Level) *DefaultLogger {
	logLevel := ERROR // 默认级别为ERROR
	if len(level) > 0 {
		logLevel = level[0]
	}

	return &DefaultLogger{
		level:  logLevel,
		logger: log.New(os.Stdout, "[qywesmartsheet] ", log.LstdFlags),
	}
}

// Debugf 调试日志
func (l *DefaultLogger) Debugf(msg string, args ...any) {
	if l.level <= DEBUG {
		l.log(DEBUG, msg, args...)
	}
}

// Infof 信息日志
func (l *DefaultLogger) Infof(msg string, args ...any) {
	if l.level <= INFO {
		l.log(INFO, msg, args...)
	}
}

// Warnf 警告日志
func (l *DefaultLogger) Warnf(msg string, args ...any) {
	if l.level <= WARN {
		l.log(WARN, msg, args...)
	}
}

// Errorf 错误日志
func (l *DefaultLogger) Errorf(msg string, args ...any) {
	if l.level <= ERROR {
		l.log(ERROR, msg, args...)
	}
}

// Fatal 致命日志
func (l *DefaultLogger) Fatal(msg string, args ...any) {
	if l.level <= FATAL {
		l.log(FATAL, msg, args...)
	}
}

// log 记录日志
func (l *DefaultLogger) log(level Level, msg string, args ...any) {
	// 格式化消息，根据参数类型进行不同处理
	if len(args) > 0 {
		// 直接修改原始args切片，避免额外内存分配
		for i, arg := range args {
			// 优先处理最常用的类型，减少类型检查次数
			// 基础类型无需转换
			switch v := arg.(type) {
			case string, int, int64, uint, uint64, float64, bool:
				// 最常用的基础类型，保持不变
			case []byte:
				// []byte类型转换为字符串
				args[i] = string(v)
			case fmt.Stringer:
				// 实现了fmt.Stringer接口的类型，使用其String()方法
				args[i] = v.String()
			// 其他整数和浮点数类型
			case int8, int16, int32, uint8, uint16, uint32, float32:
				// 保持不变，fmt.Sprintf可以直接处理
			default:
				// 复杂类型转换为JSON字符串
				if jsonStr, err := jsoniter.MarshalToString(arg); err == nil {
					args[i] = jsonStr
				} else {
					// 转换失败时使用默认格式化
					args[i] = fmt.Sprintf("%v", arg)
				}
			}
		}
		// 使用格式化后的参数构建最终消息
		msg = fmt.Sprintf(msg, args...)
	}

	// 输出日志
	l.logger.Printf("%s %s %s", time.Now().Format("2006-01-02 15:04:05"), level, msg)
}
