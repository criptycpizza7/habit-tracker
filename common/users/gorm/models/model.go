package usermodels

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID           uuid.UUID `gorm:"primary_key;type:uuid;default:gen_random_uuid()"`
	Username     string    `gorm:"unique"`
	Password     string
	TG_ID        int64  `gorm:"unique;type:bigint;column:tg_id"`
	TG_Confirmed bool   `gorm:"default:false;column:tg_confirmed"`
	TG_Code      string `gorm:"column:tg_code"`
}

type RefreshToken struct {
	gorm.Model
	UserID    uuid.UUID `gorm:"unique"`
	User      User
	Token     string
	ExpiresAt time.Time
	Revoked   bool `gorm:"default:false"`
}
