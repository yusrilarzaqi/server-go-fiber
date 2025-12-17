package database

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	// User Roles
	RoleAdmin  = "admin"
	RoleMember = "member"

	// Book Statuses
	StatusAvailable       = "available"
	StatusBorrowed        = "borrowed"
	BookStatusReserved    = "reserved"
	BookStatusMaintenance = "maintenance"
	BookStatusLost        = "lost"

	// Borrowe Statuses
	BorrowStatusBorrowed = "borrowed"
	BorrowStatusReturned = "returned"
	BorrowStatusOverdue  = "overdue"
	BorrowStatusLost     = "lost"
)

type User struct {
	ID        uuid.UUID `gorm:"primary_key;unique;type:uuid;column:id;" json:"id"`
	Username  string    `gorm:"type:varchar(255);not null;unique" json:"username"`
	Email     string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	Password  string    `gorm:"type:varchar(255);not null" json:"-"` // Hashed password
	Avatar    string    `gorm:"type:varchar(255);"`
	Role      string    `gorm:"type:varchar(255);not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Book struct {
	ID        uuid.UUID `gorm:"primary_key;unique;type:uuid;column:id;" json:"id"`
	Title     string    `gorm:"type:varchar(255);not null" json:"title"`
	Author    string    `gorm:"type:varchar(255);not null" json:"author"`
	Image     string    `gorm:"type:varchar(255);" json:"image"`
	Status    string    `gorm:"type:varchar(255);default:'available'" json:"status"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type BorrowedBook struct {
	ID         uuid.UUID `gorm:"primaryKey;unique;type:uuid;column:id;" json:"id"`
	UserID     uuid.UUID `gorm:"not null;index"`
	User       User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;foreignkey:UserID"`
	BookID     uuid.UUID `gorm:"not null;index"`
	Book       Book      `gorm:"foreignkey:BookID"`
	Status     string    `gorm:"type:varchar(255);not null;default:'borrowed'" json:"status"`
	DueDate    time.Time `gorm:"not null"`
	BorrowedAt time.Time `gorm:"autoCreateTime" json:"borrowed_at"`
	ReturnedAt *time.Time
}

type RefreshToken struct {
	gorm.Model
	Token     string    `gorm:"type:varchar(255);not null;uniqueIndex"`
	UserID    uuid.UUID `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID"`
	ExpiresAt time.Time `gorm:"not null"`
	Revoked   bool      `gorm:"default:false"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}

	return
}

func (b *BorrowedBook) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	return
}

func (b *Book) BeforeCreate(tx *gorm.DB) (err error) {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}

	return
}

// IsExpired mengecek apakah token sudah expired
func (rt *RefreshToken) IsExpired() bool {
	return time.Now().After(rt.ExpiresAt)
}

// IsValid mengecek apakah token masih valid
func (rt *RefreshToken) IsValid() bool {
	return !rt.Revoked && !rt.IsExpired()
}

// GetRemainingTime mendapatkan sisa waktu token
func (rt *RefreshToken) GetRemainingTime() time.Duration {
	return time.Until(rt.ExpiresAt)
}

// ToResponse mengubah ke format response
func (rt *RefreshToken) ToResponse() map[string]any {
	return map[string]any{
		"token":      rt.Token,
		"expires_at": rt.ExpiresAt.Format(time.RFC3339),
		"revoked":    rt.Revoked,
		"created_at": rt.CreatedAt.Format(time.RFC3339),
	}
}
