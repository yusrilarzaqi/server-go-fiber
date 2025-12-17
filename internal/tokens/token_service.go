package tokens

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"server-go-fiber/internal/database"
	"server-go-fiber/internal/errs"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Claims struct {
	UserId string `json:"user_id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type RefreshTokenService struct {
	DB *gorm.DB
}

func NewTokenService(db *gorm.DB) *RefreshTokenService {
	return &RefreshTokenService{
		DB: db,
	}
}

func getExpiryTime(expiry time.Duration) time.Time {
	return time.Now().Add(expiry)
}

// GenerateRefreshToken membuat JWT refresh token
func (s *RefreshTokenService) GenerateRefreshToken(userID uuid.UUID, secret, email, role string) (*database.RefreshToken, error) {

	// tokens, err := s.GetUserActiveTokens(userID)
	// if err == nil {
	// 	if len(tokens) > 0 {
	// 		for _, token := range tokens {
	// 			if err := s.RevokeRefreshToken(token.Token); err != nil {
	// 				return nil, errs.ErrRTokenFailed
	// 			}
	// 		}
	// 	}
	// }

	expiresAt := time.Now().Add(time.Hour * 24 * 7) // 7 hari

	claims := &Claims{
		UserId: userID.String(),
		Email:  email,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	refreshToken := &database.RefreshToken{
		Token:     tokenString,
		UserID:    userID,
		ExpiresAt: expiresAt,
		Revoked:   false,
	}

	if err := s.DB.Create(&refreshToken).Error; err != nil {
		return nil, errs.ErrRTokenFailed
	}

	return refreshToken, nil
}

// ValidateRefreshToken memvalidasi token refresh
func (s *RefreshTokenService) ValidateRefreshToken(tokenString string) (*database.RefreshToken, error) {
	var refreshToken database.RefreshToken
	if err := s.DB.Where("token = ?", tokenString).Preload("User").First(&refreshToken).Error; err != nil {
		return nil, err
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("Refresh token not found")
	}

	if time.Now().After(refreshToken.ExpiresAt) {
		return nil, errors.New("Refresh token expired")
	}

	if refreshToken.Revoked {
		return nil, errors.New("Refresh token revoked")
	}

	// opsional
	// if !refreshToken.User.IsActive {
	// 	return nil, errors.New("User is not active")
	// }

	return &refreshToken, nil
}

// RevokeToken dengan Redis untuk real-time revocation check
// func (s *RefreshTokenService) RevokeToken(tokenString string, userID uuid.UUID) error {
// 	ctx := context.Background()
//
// 	// 1. Mark as revoked in database
// 	result := s.DB.Model(&database.RefreshToken{}).
// 		Where("token = ? AND user_id = ?", tokenString, userID).
// 		Updates(map[string]any{
// 			"revoked":    true,
// 			"revoked_at": time.Now(),
// 		})
//
// 	if result.Error != nil {
// 		return result.Error
// 	}
//
// 	if result.RowsAffected == 0 {
// 		return errors.New("Token Not Found")
// 	}
//
// 	// 2. Add to redis revocation list denan TTL
// 	// Key: "revoked_tokens:<token_hash>"
// 	token_key := "revoked_token" + hashToken(tokenString)
//
// 	// Set dengan expiry sesuai expiry (atau 30 hari)
// 	if err := s.r.Set(ctx, token_key, "revoked", 30*24*time.Hour).Err(); err != nil {
// 		log.Println("Failed to set token key in redis: ", err)
// 	}
//
// 	// 3. Invalidate semua session user di Redis (optional)
// 	session_key := "user_sessions" + userID.String()
// 	s.r.Del(ctx, session_key) // Hapus semua session user.
//
// 	return nil
// }

// RevokeRefreshToken mencabut/menonaktifkan token
func (s *RefreshTokenService) RevokeRefreshToken(refreshToken string) error {
	// cek dulu revoke true atau false
	if err := s.DB.Where("token = ?", refreshToken).First(&database.RefreshToken{}).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return err
	}

	result := s.DB.Model(&database.RefreshToken{}).
		Where("token = ?", refreshToken).
		Update("revoked", true)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return errors.New("Token Not Found")
	}

	return nil
}

// RevokeAllUserTokens mencabut/menonaktifkan semua token user
func (s *RefreshTokenService) RevokeAllUserTokens(userID uuid.UUID) error {
	return s.DB.Model(&database.RefreshToken{}).
		Where("user_id = ? AND revoked = ?", userID, false).
		Update("revoked", true).Error
}

// CleanupExpiredTokens menghapus token yang sudah expired (corn job)
func (s *RefreshTokenService) CleanupExpiredTokens() (int64, error) {
	result := s.DB.Where("expires_at < ?", time.Now()).Delete(&database.RefreshToken{})
	return result.RowsAffected, result.Error
}

// GetUserActiveTokens mengambil semua active token users
func (s *RefreshTokenService) GetUserActiveTokens(userID uuid.UUID) ([]database.RefreshToken, error) {
	var tokens []database.RefreshToken
	err := s.DB.Where("user_id = ? AND revoked = ? AND expires_at > ?",
		userID, false, time.Now()).
		Find(&tokens).Error

	return tokens, err
}

func generateRandomToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(bytes), nil
}

func hashToken(token string) string {
	// Gunakan hash yang aman (contoh sederhana)
	return token[:32] // Dalam production, gunakan sha256
}
