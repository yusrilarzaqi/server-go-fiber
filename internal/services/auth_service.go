package services

import (
	"errors"
	"log"
	"server-go-fiber/internal/auth"
	"server-go-fiber/internal/config"
	"server-go-fiber/internal/database"
	"server-go-fiber/internal/errs"
	"server-go-fiber/internal/tokens"
	"time"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AuthService struct {
	DB           *gorm.DB
	Cfg          *config.Config
	TokenService *tokens.RefreshTokenService
}

func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
	return &AuthService{
		DB:           db,
		Cfg:          cfg,
		TokenService: tokens.NewTokenService(db),
	}
}

func (s *AuthService) Register(name, email, password string) (*database.User, error) {
	var existingUser database.User

	if err := s.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return nil, errs.ErrDuplicateEmail
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errs.ErrDatabase
	}

	hashedPassword, err := database.HashPassword(password, s.Cfg.BcryptCost)
	if err != nil {
		return nil, errs.ErrHashPassword
	}

	user := &database.User{
		Username:  name,
		Email:     email,
		Password:  hashedPassword,
		Role:      database.RoleMember,
		CreatedAt: time.Now(),
	}

	if err := s.DB.Create(user).Error; err != nil {
		return nil, errs.ErrCreateUser
	}

	return user, nil
}

func (s *AuthService) Login(email, password string) (*database.User, string, string, time.Time, error) {
	var user database.User

	// cek jika user ada
	if err := s.DB.Where("email = ?", email).First(&user).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", "", time.Time{}, errs.ErrCredentials
		}
		return nil, "", "", time.Time{}, errs.ErrDatabase
	}

	// jek jika password sama
	if !auth.CheckPasswordHash(password, user.Password) {
		return nil, "", "", time.Time{}, errs.ErrCredentials
	}

	// generate access token
	accessToken, err := tokens.GenerateAccessToken(user.ID, user.Email, user.Role, s.Cfg.JWTAccessSecret, s.Cfg.AccessTokenExpiry)
	if err != nil {
		return nil, "", "", time.Time{}, errs.ErrAuthAccessToken
	}

	// revoke all refresh token yang dimiliki oleh user
	if err := s.TokenService.RevokeAllUserTokens(user.ID); err != nil {
		return nil, "", "", time.Time{}, errs.ErrRTokenFailed
	}

	// generate refresh token
	refreshToken, err := s.TokenService.GenerateRefreshToken(user.ID, s.Cfg.JWTRefreshSecret, user.Email, user.Role)
	if err != nil {
		return nil, "", "", time.Time{}, errs.ErrAuthRefresh
	}

	return &user, accessToken, refreshToken.Token, time.Now().Add(s.Cfg.RefreshTokenExpiry), nil
}

func (s *AuthService) RefreshToken(newRefreshTokenString string) (string, time.Time, error) {
	var token database.RefreshToken

	if err := s.DB.
		Preload("User"). // NOTE - Gunakan preload akan mengambil data semua user
		Where("token = ?", newRefreshTokenString).
		First(&token).Error; err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Println("Token not found from DB")
			return "", time.Time{}, fiber.NewError(fiber.StatusUnauthorized, "Invalid refresh token")
		}
		return "", time.Time{}, fiber.NewError(fiber.StatusInternalServerError, "Database error during refresh token check")
	}

	// generate new access token
	accessToken, err := tokens.GenerateAccessToken(token.UserID, token.User.Email, token.User.Role, s.Cfg.JWTAccessSecret, s.Cfg.AccessTokenExpiry)
	if err != nil {
		return "", time.Time{}, fiber.NewError(fiber.StatusInternalServerError, "Failed to generate access token")
	}

	// generate new refresh token
	expiresAt := time.Now().Add(s.Cfg.RefreshTokenExpiry)

	return accessToken, expiresAt, nil
}

func (s *AuthService) Logout(refreshTokenString string) error {
	var rt database.RefreshToken

	err := s.DB.Where("token = ?", refreshTokenString).First(&rt).Error
	if err != nil {
		return errs.ErrUnauthorized
	}

	if rt.Revoked {
		return errs.ErrUnauthorized
	}

	rt.Revoked = true

	return s.DB.Save(&rt).Error
}
