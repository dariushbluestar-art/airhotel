package models

import "time"

// در این فایل، فقط تگ‌های validate به سه فیلد Name, Email و Password اضافه شده است
type User struct {
	ID uint `gorm:"primaryKey" json:"id"`
	// تغییر: اضافه شدن تگ validate برای الزامی بودن و حداقل طول
	Name string `json:"name" validate:"required,min=2"`
	// تغییر: اضافه شدن تگ validate برای الزامی بودن و فرمت ایمیل
	Email string `gorm:"unique" json:"email" validate:"required,email"`
	// تغییر: اضافه شدن تگ validate برای الزامی بودن و حداقل طول
	Password  string    `json:"-" validate:"required,min=6"`
	CreatedAt time.Time `json:"created_at"`
}
