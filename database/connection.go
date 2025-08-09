// database/database.go
package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() {
	// تلاش برای خواندن فایل .env، اما در صورت نبود آن برنامه متوقف نمی‌شود
	if err := godotenv.Load(); err != nil {
		log.Println("فایل .env پیدا نشد، از متغیرهای محیطی استفاده می‌شود.")
	}

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Tehran",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
		os.Getenv("DB_PORT"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("اتصال به دیتابیس برقرار نشد: %v", err)
	}

	DB = db
	fmt.Println("✅ اتصال به پایگاه داده موفق بود")
}
