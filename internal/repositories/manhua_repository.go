package repository

import (
	"github.com/Moustik06/ComicsCollector/internal/models"
	"gorm.io/gorm"
)

type ManhuaRepository struct {
	db *gorm.DB
}

func NewManhuaRepository(db *gorm.DB) *ManhuaRepository {
	return &ManhuaRepository{db: db}
}

func (r *ManhuaRepository) CreateIfNotExists(manhua *models.Manhua) error {
	return r.db.FirstOrCreate(manhua, "comic_path = ?", manhua.ComicPath).Error
}

func (r *ManhuaRepository) FindByPath(comicPath string) (*models.Manhua, error) {
	var manhua models.Manhua
	err := r.db.First(&manhua, "comic_path = ?", comicPath).Error
	return &manhua, err
}

func (r *ManhuaRepository) IncrementCount(comicPath string) error {
	return r.db.Model(&models.Manhua{}).
		Where("comic_path = ?", comicPath).
		Update("count", gorm.Expr("count + ?", 1)).Error
}
func (r *ManhuaRepository) GetAllComicPaths() ([]string, error) {
	var comicPaths []string
	err := r.db.Model(&models.Manhua{}).Pluck("comic_path", &comicPaths).Error
	return comicPaths, err
}

func (r *ManhuaRepository) GetUnreportedComicPaths() ([]string, error) {
	var comicPaths []string
	err := r.db.Model(&models.Manhua{}).
		Where("is_reported = ?", false).
		Pluck("comic_path", &comicPaths).Error
	return comicPaths, err
}

func (r *ManhuaRepository) MarkAsReported(comicPaths []string) error {
	return r.db.Model(&models.Manhua{}).
		Where("comic_path IN ?", comicPaths).
		Update("is_reported", true).Error
}
