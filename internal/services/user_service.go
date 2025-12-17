package services

import (
	"errors"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type UserService struct {
	DB  *gorm.DB
	Cfg *config.Config
}

func NewUserService(db *gorm.DB, cfg *config.Config) *UserService {
	return &UserService{
		DB:  db,
		Cfg: cfg,
	}
}

func (s *UserService) ListUsers(page, pageSize int) ([]database.User, int64, error) {
	var users []database.User
	var total int64

	if err := s.DB.Model(&database.User{}).Count(&total).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to count users")
	}

	offset := max(0, (page-1)*pageSize)

	if err := s.DB.Select("id", "username", "email").Limit(pageSize).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, fiber.NewError(fiber.StatusInternalServerError, "Failed to retrive user")
	}

	return users, total, nil
}

func (s *UserService) CreateUser(username, email, password, role string) (*database.User, error) {
	var existingUser database.User

	if err := s.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, fiber.NewError(fiber.StatusConflict, "User with this email already exists")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Database error during create user check")
	}

	hashedPassword, err := database.HashPassword(password, s.Cfg.BcryptCost)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to hash password")
	}

	user := &database.User{
		Username:  username,
		Email:     email,
		Password:  hashedPassword,
		Role:      role,
		CreatedAt: time.Now(),
	}

	if err := s.DB.Create(user).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to create user")
	}

	return user, nil
}

func (s *UserService) GetUser(id string) (database.User, error) {
	var user database.User

	if err := s.DB.Where("id = ?", id).First(&user).Error; err != nil {
		return database.User{}, fiber.NewError(fiber.StatusNotFound, "User not found")
	}

	return user, nil
}

func (s *UserService) UpdateUser(id, username, email, password, role string) (*database.User, error) {
	var user database.User

	if err := s.DB.Where("id = ?", id).First(&user).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusNotFound, "User not found")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Database error during update check")
	}

	hashedPassword, err := database.HashPassword(password, s.Cfg.BcryptCost)
	if err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to hash password")
	}

	updatedUser := &database.User{
		Username: username,
		Email:    email,
		Password: hashedPassword,
		Role:     role,
	}

	if err := s.DB.Model(&user).Updates(updatedUser).Error; err != nil {
		return nil, fiber.NewError(fiber.StatusInternalServerError, "Failed to update user")
	}

	return updatedUser, nil
}

func (s *UserService) DeleteUser(id string) error {
	if err := s.DB.Where("id = ?", id).Delete(&database.User{}).Error; err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, "Failed to delete user")
	}

	return nil
}
