package models

import "time"

type User struct {
	ID      string   `gorm:"primaryKey"`
	Manhuas []Manhua `gorm:"many2many:user_manhuas"`
}

type UserManhua struct {
	UserID    string    `gorm:"primaryKey"`
	ComicPath string    `gorm:"primaryKey"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}
