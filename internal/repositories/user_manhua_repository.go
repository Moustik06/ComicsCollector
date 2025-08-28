package repository

import (
	"github.com/Moustik06/ComicsCollector/internal/models"
	"gorm.io/gorm"
)

type UserManhuaRepository struct {
	db *gorm.DB
}

func NewUserManhuaRepository(db *gorm.DB) *UserManhuaRepository {
	return &UserManhuaRepository{db: db}
}

func (r *UserManhuaRepository) CreateIfNotExists(userManhua *models.UserManhua) error {
	return r.db.FirstOrCreate(userManhua,
		"user_id = ? AND comic_path = ?",
		userManhua.UserID,
		userManhua.ComicPath,
	).Error
}

func (r *UserManhuaRepository) Exists(userID string, comicPath string) (bool, error) {
	var count int64
	err := r.db.Model(&models.UserManhua{}).
		Where("user_id = ? AND comic_path = ?", userID, comicPath).
		Count(&count).Error
	return count > 0, err
}
