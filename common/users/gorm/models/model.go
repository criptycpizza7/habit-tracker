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
	TG_ID    int64 `gorm:"unique;type:bigint;column:tg_id"`
}

type RefreshToken struct {
	gorm.Model
	UserID    uuid.UUID `gorm:"unique"`
	User      User
	Token     string
	ExpiresAt time.Time
	Revoked   bool `gorm:"default:false"`
}

type TgLinkCode struct {
	gorm.Model
	UserID    uuid.UUID
	User      User
	Code      string
	ExpiresAt time.Time
}
