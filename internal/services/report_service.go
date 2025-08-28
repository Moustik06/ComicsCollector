package service

import (
	"bytes"
	"fmt"
	"github.com/Moustik06/ComicsCollector/internal/models"
	repository "github.com/Moustik06/ComicsCollector/internal/repositories"
)

type ReportService struct {
	manhuaRepo *repository.ManhuaRepository
}

func NewReportService(manhuaRepo *repository.ManhuaRepository) *ReportService {
	return &ReportService{
		manhuaRepo: manhuaRepo,
	}
}

func (s *ReportService) GenerateScraperReport() (*models.Report, error) {

	comicPaths, err := s.manhuaRepo.GetUnreportedComicPaths()
	if err != nil {
		return nil, fmt.Errorf("failed to get unreported comic paths: %w", err)
	}

	if len(comicPaths) == 0 {
		return nil, nil
	}

	var buffer bytes.Buffer
	for _, path := range comicPaths {
		line := fmt.Sprintf("scraper.add_specific_comic(\"%s\")\n", path)
		buffer.WriteString(line)
	}

	if err := s.manhuaRepo.MarkAsReported(comicPaths); err != nil {
		return nil, fmt.Errorf("failed to mark manhuas as reported: %w", err)
	}

	return &models.Report{
		FileBuffer: buffer.Bytes(),
	}, nil
}
