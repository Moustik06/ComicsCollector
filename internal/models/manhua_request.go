package models

import (
	_ "gorm.io/gorm"
	"time"
)

type Manhua struct {
	ComicPath  string    `gorm:"primaryKey"`
	Count      int       `gorm:"default:0"`
	CreatedAt  time.Time `gorm:"autoCreateTime"`
	Users      []User    `gorm:"many2many:user_manhuas"`
	IsReported bool      `gorm:"default:false"`
}
