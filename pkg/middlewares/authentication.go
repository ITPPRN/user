package middlewares

import (
	"fmt"
	"sync"

	"github.com/gofiber/fiber/v2"

	"user-service/logs"
	"user-service/modules/entities/models"
)

var (
	internalSecret string
	once           sync.Once
)

func InitInternalSecret(internalSec string) {
	once.Do(func() {
		internalSecret = internalSec
	})
}

// InternalAuth: Middleware สำหรับตรวจสอบรหัสผ่านระหว่าง Service
func InternalAuth(handler models.TokenHandler) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. ดึงรหัสลับจาก Header
		secret := c.Get("X-Internal-Secret")

		// 2. ตรวจสอบว่ามีค่าส่งมาไหม และตรงกับที่ตั้งไว้ใน Config หรือไม่
		if secret == "" || secret != internalSecret {
			return unauthorizedResponse(c, "Invalid or missing Internal Secret.")
		}

		// 3. ถ้าผ่าน ให้ไปต่อที่ Handler หลัก
		logs.Infof("🔑 Internal Access Authorized for IP: %s", c.IP())
		return handler(c)
	}
}

func unauthorizedResponse(c *fiber.Ctx, message string) error {
	logs.Debugf("Access Denied: %s", message)
	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"status":     "Unauthorized",
		"statusCode": fiber.StatusUnauthorized,
		"message":    fmt.Sprintf("Error: %s", message),
	})
}
