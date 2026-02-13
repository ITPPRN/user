package middlewares

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"

	"user-service/logs"
)

func TestInternalAuth(t *testing.T) {
	cleanup := logs.Init(false)
	defer cleanup()
	
	// 1. Setup: จำลองรหัสลับที่ดึงมาจาก Config
	testSecret := "my-super-secret"
	InitInternalSecret(testSecret)

	// สร้าง Fiber App สำหรับทดสอบ
	app := fiber.New()

	// สร้าง Handler หลอกๆ (Mock Handler) ที่จะรันถ้าผ่าน Middleware
	mockHandler := func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": "passed"})
	}

	// กำหนด Route ที่ใช้ Middleware ตัวนี้
	app.Get("/test", InternalAuth(mockHandler))

	// 2. Define Test Cases
	tests := []struct {
		name           string
		headerSecret   string
		expectedStatus int
	}{
		{
			name:           "✅ Pass: Correct Secret Provided",
			headerSecret:   testSecret,
			expectedStatus: fiber.StatusOK,
		},
		{
			name:           "❌ Fail: Wrong Secret Provided",
			headerSecret:   "wrong-password",
			expectedStatus: fiber.StatusUnauthorized,
		},
		{
			name:           "❌ Fail: Missing Header",
			headerSecret:   "",
			expectedStatus: fiber.StatusUnauthorized,
		},
	}

	// 3. Run Tests
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// สร้าง Request จำลอง
			req := httptest.NewRequest("GET", "/test", nil)
			if tt.headerSecret != "" {
				req.Header.Set("X-Internal-Secret", tt.headerSecret)
			}

			// ส่ง Request เข้าไปใน App
			resp, _ := app.Test(req)

			// ตรวจสอบผลลัพธ์ (Assertion)
			assert.Equal(t, tt.expectedStatus, resp.StatusCode)
		})
	}
}
