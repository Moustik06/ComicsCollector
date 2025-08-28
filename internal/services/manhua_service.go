package service

import (
	"fmt"
	"github.com/Moustik06/ComicsCollector/internal/models"
	repository "github.com/Moustik06/ComicsCollector/internal/repositories"
	"gorm.io/gorm"
)

type ManhuaService struct {
	manhuaRepo     *repository.ManhuaRepository
	userRepo       *repository.UserRepository
	userManhuaRepo *repository.UserManhuaRepository
	db             *gorm.DB
}

func NewManhuaService(
	manhuaRepo *repository.ManhuaRepository,
	userRepo *repository.UserRepository,
	userManhuaRepo *repository.UserManhuaRepository,
	db *gorm.DB,
) *ManhuaService {
	return &ManhuaService{
		manhuaRepo:     manhuaRepo,
		userRepo:       userRepo,
		userManhuaRepo: userManhuaRepo,
		db:             db,
	}
}

func (s *ManhuaService) AddUserManhua(userID string, comicPath string) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		user := &models.User{ID: userID}
		if err := s.userRepo.CreateIfNotExists(user); err != nil {
			return fmt.Errorf("failed to create user: %w", err)
		}

		manhua := &models.Manhua{ComicPath: comicPath}
		if err := s.manhuaRepo.CreateIfNotExists(manhua); err != nil {
			return fmt.Errorf("failed to create manhua: %w", err)
		}

		userManhua := &models.UserManhua{
			UserID:    userID,
			ComicPath: comicPath,
		}
		if err := s.userManhuaRepo.CreateIfNotExists(userManhua); err != nil {
			return fmt.Errorf("failed to create user-manhua association: %w", err)
		}

		return s.manhuaRepo.IncrementCount(comicPath)
	})
}
