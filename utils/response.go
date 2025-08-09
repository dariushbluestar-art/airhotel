package utils

// ErrorResponse ساختار استاندارد برای تمام پاسخ‌های خطا در API است
type ErrorResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
