package logs

import (
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var logger *zap.Logger

// func Loginit() func() {
// 	config := zap.NewDevelopmentConfig()
// 	config.EncoderConfig.TimeKey = "timestamp"
// 	config.EncoderConfig.EncodeTime = customTimeEncoder
// 	config.EncoderConfig.StacktraceKey = ""

// 	var err error
// 	logger, err = config.Build(zap.AddCaller(), zap.AddCallerSkip(1))
// 	if err != nil {
// 		panic(err)
// 	}
// 	// defer func() {
// 	// 	if err := logger.Sync(); err != nil {
// 	//         handleSyncError(err)
// 	//     }
// 	// }()
// 	return func() {
// 		if err := logger.Sync(); err != nil {fsdefsdf
// 			handleSyncError(err)
// 		}
// 	}

func Init(isProduction bool) func() {
	var config zap.Config

	if isProduction {
		// PROD: JSON Format
		config = zap.NewProductionConfig()
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	} else {
		// DEV: Console Format
		config = zap.NewDevelopmentConfig()
		config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		config.EncoderConfig.TimeKey = "timestamp"
		config.EncoderConfig.EncodeTime = customTimeEncoder
	}

	// config.EncoderConfig.StacktraceKey = "" // เปิดปิดตามใจชอบ

	var err error
	// Init Logger
	logger, err = config.Build(zap.AddCaller(), zap.AddCallerSkip(1))
	if err != nil {
		panic(err)
	}

	return func() {
		if err := logger.Sync(); err != nil {
			handleSyncError(err)
		}
	}
}

func handleSyncError(err error) {
	// รายการ Error ที่ "ไม่อันตราย" สำหรับการ Sync ลง Terminal/Console
	ignoredErrors := []string{
		"inappropriate ioctl for device",
		"invalid argument",
		"bad file descriptor",
		"enotty",
	}

	for _, msg := range ignoredErrors {
		if containsIgnoreCase(err.Error(), msg) {
			return // เป็น Error ปกติของระบบ terminal ให้ข้ามไปเลย
		}
	}

	// ถ้าหลุดจากข้างบนมา แสดงว่าเป็น Error ที่อาจจะร้ายแรงจริงๆ ให้พิมพ์ออกมาดู
	fmt.Printf("logger Sync Error (Potential Issue): %v\n", err)
}

func containsIgnoreCase(str, substr string) bool {
	return strings.Contains(strings.ToLower(str), strings.ToLower(substr))
}

// func Info(message string, fields ...zap.Field) {
// 	logger.Info(message, fields...)
// }

func Info(message interface{}, fields ...zap.Field) {
	if message == nil {
		return
	}
	switch v := message.(type) {
	case string:
		logger.Info(v, fields...)
	case error:
		// กรณีอยาก log error แบบ info (เช่น แจ้งเตือนเบาๆ)
		fields = append(fields, zap.Error(v))
		logger.Info(v.Error(), fields...)
	default:
		logger.Info(fmt.Sprintf("%v", v), fields...)
	}
}

//	func Debug(message string, fields ...zap.Field) {
//		logger.Debug(message, fields...)
//	}
func Debug(message interface{}, fields ...zap.Field) {
	if message == nil {
		return
	}
	switch v := message.(type) {
	case string:
		logger.Debug(v, fields...)
	case error:
		fields = append(fields, zap.Error(v))
		logger.Debug(v.Error(), fields...)
	default:
		logger.Debug(fmt.Sprintf("%v", v), fields...)
	}
}

//	func Warn(message string, fields ...zap.Field) {
//		logger.Warn(message, fields...)
//	}
func Warn(message interface{}, fields ...zap.Field) {
	if message == nil {
		return
	}

	switch v := message.(type) {
	case error:
		fields = append(fields, zap.Error(v))
		logger.Warn(v.Error(), fields...)
	case string:
		logger.Warn(v, fields...)
	default:

		logger.Warn(fmt.Sprintf("%v", v), fields...)
	}
}

//	func Error(message interface{}, fields ...zap.Field) {
//		switch v := message.(type) {
//		case error:
//			logger.Error(v.Error(), fields...)
//		case string:
//			logger.Error(v, fields...)
//		}
//	}
func Error(message interface{}, fields ...zap.Field) {
	if message == nil {
		return
	}
	switch v := message.(type) {
	case error:

		fields = append(fields, zap.Error(v))
		logger.Error(v.Error(), fields...)
	case string:
		logger.Error(v, fields...)
	default:

		logger.Error(fmt.Sprintf("%v", v), fields...)
	}
}

//	func Fatal(message string, fields ...zap.Field) {
//		logger.Fatal(message, fields...)
//	}
func Fatal(message interface{}, fields ...zap.Field) {
	if message == nil {
		logger.Fatal("nil", fields...)
		return
	}

	switch v := message.(type) {
	case error:
		fields = append(fields, zap.Error(v))
		logger.Fatal(v.Error(), fields...)
	case string:
		logger.Fatal(v, fields...)
	default:
		logger.Fatal(fmt.Sprintf("%v", v), fields...)
	}
}
func Infof(format string, args ...interface{}) {
	logger.Info((fmt.Sprintf(format, args...)))
}
func Warnf(format string, args ...interface{}) {
	logger.Warn((fmt.Sprintf(format, args...)))
}
func Debugf(format string, args ...interface{}) {
	logger.Debug((fmt.Sprintf(format, args...)))
}

func Errorf(format string, args ...interface{}) {
	logger.Error((fmt.Sprintf(format, args...)))
}

func Fatalf(format string, args ...interface{}) {
	logger.Fatal(fmt.Sprintf(format, args...))
}

// func LogHttp(c *fiber.Ctx) error {
// 	Infof("HTTP request - status: %d, method: %s, path: %s, ip: %s",
// 		c.Response().StatusCode(),
// 		c.Method(),
// 		c.Path(),
// 		c.IP(),
// 	)
// 	start := time.Now()

// 	err := c.Next()

// 	duration := time.Since(start)

//		Infof("HTTP response - status: %d, method: %s, path: %s, ip: %s, duration: %s",
//			c.Response().StatusCode(),
//			c.Method(),
//			c.Path(),
//			c.IP(),
//			duration,
//		)
//		return err
//	}
func LogHttp(c *fiber.Ctx) error {
	start := time.Now()
	err := c.Next()
	duration := time.Since(start)

	Infof("HTTP | %d | %s | %s | %s | %v",
		c.Response().StatusCode(),
		c.Method(),
		c.Path(),
		c.IP(),
		duration,
	)
	return err
}

func customTimeEncoder(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
	enc.AppendString(t.Format("2006-01-02 15:04:05"))
}

func InitTest() {
	logger = zap.NewNop()
}

func GetLogger() *zap.Logger {
	return logger
}
