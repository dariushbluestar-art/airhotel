package user

import (
	"airhotel-api/database"
	"airhotel-api/internal/models"
	// "airhotel-api/utils"  <-- This line was removed
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var LogChannel = make(chan string)
var validate = validator.New()

type CreateUserInput struct {
	Name     string `json:"name" validate:"required,min=2"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

func sendWelcomeEmail(email string, logChan chan<- string) {
	log.Printf("Preparing to send welcome email to %s...", email)
	time.Sleep(3 * time.Second)
	resultMessage := fmt.Sprintf("✅ Welcome email successfully sent to %s", email)
	logChan <- resultMessage
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// @Summary Create a new user
// @Description Register a new user with name, email, and password.
// @Tags Users
// @Accept json
// @Produce json
// @Param user body CreateUserInput true "User info for registration"
// @Success 201 {object} models.User
// @Failure 400 {object} utils.ErrorResponse
// @Failure 422 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /users [post]
func CreateUser(c *fiber.Ctx) error {
	var input CreateUserInput

	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid JSON input")
	}
	if err := validate.Struct(input); err != nil {
		return err
	}
	hashedPassword, err := HashPassword(input.Password)
	if err != nil {
		return errors.New("error processing password")
	}
	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: hashedPassword,
	}
	if err := database.DB.Create(&user).Error; err != nil {
		return errors.New("could not create user")
	}

	go sendWelcomeEmail(user.Email, LogChannel)

	return c.Status(201).JSON(user)
}

// ... بقیه توابع بدون تغییر ...
func Login(c *fiber.Ctx) error {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.BodyParser(&input); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Cannot parse JSON")
	}
	var user models.User
	if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Invalid credentials")
	}
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(os.Getenv("JWT_SECRET")))
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Could not log in")
	}
	return c.JSON(fiber.Map{"token": t})
}
func GetUsers(c *fiber.Ctx) error {
	var users []models.User
	if err := database.DB.Find(&users).Error; err != nil {
		return errors.New("error reading users")
	}
	return c.JSON(users)
}
func GetUserByID(c *fiber.Ctx) error {
	id := c.Params("id")
	var user models.User
	if err := database.DB.First(&user, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "user not found")
	}
	return c.JSON(user)
}
func DeleteUser(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := database.DB.Delete(&models.User{}, id).Error; err != nil {
		return fiber.NewError(fiber.StatusNotFound, "user to delete not found")
	}
	return c.SendString("user deleted successfully")
}
