package middleware

import (
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	// این خط اصلاح شده است
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired یک Middleware برای بررسی توکن JWT است
func AuthRequired(c *fiber.Ctx) error {
	// ۱. خواندن هدر Authorization
	authHeader := c.Get("Authorization")
	if authHeader == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Missing authorization header"})
	}

	// هدر باید به فرمت "Bearer <token>" باشد. ما توکن را جدا می‌کنیم.
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid authorization format"})
	}

	// ۲. اعتبارسنجی توکن
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// الگوریتم امضا را چک می‌کنیم
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fiber.NewError(fiber.StatusUnauthorized, "Unexpected signing method")
		}
		// کلید امنیتی را برای بررسی امضا برمی‌گردانیم
		return []byte(os.Getenv("JWT_SECRET")), nil
	})

	if err != nil || !token.Valid {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Invalid or expired token"})
	}

	// ۳. استخراج اطلاعات از توکن و ارسال به هندلر بعدی
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to parse claims"})
	}

	// ما user_id را از توکن استخراج کرده و در c.Locals ذخیره می‌کنیم
	// تا در هندلر بعدی (مثلاً CreateReservation) به آن دسترسی داشته باشیم
	c.Locals("user_id", claims["user_id"])

	// اگر همه چیز موفق بود، به درخواست اجازه عبور می‌دهیم
	return c.Next()
}
