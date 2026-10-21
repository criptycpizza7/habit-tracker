package usermodels

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID       uuid.UUID `gorm:"primary_key;type:uuid;default:gen_random_uuid()"`
	Username string    `gorm:"unique"`
	Password string
}

type RefreshToken struct {
	gorm.Model
	UserID    uuid.UUID `gorm:"unique"`
	User      User
	Token     string
	ExpiresAt time.Time
	Revoked   bool `gorm:"default:false"`
}
