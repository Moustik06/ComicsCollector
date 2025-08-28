package bot_handler

import (
	service "github.com/Moustik06/ComicsCollector/internal/services"
	"github.com/bwmarrin/discordgo"
	"github.com/robfig/cron/v3"
	"log"
	"os"
)

const ReportFileName = "scraper_commands.txt"

type CronHandler struct {
	cron          *cron.Cron
	discord       *discordgo.Session
	targetChannel string
	reportService *service.ReportService
}

func NewCronHandler(discord *discordgo.Session, targetChannel string, reportService *service.ReportService) *CronHandler {
	return &CronHandler{
		cron:          cron.New(),
		discord:       discord,
		targetChannel: targetChannel,
		reportService: reportService,
	}
}

func (h *CronHandler) Start() {
	_, err := h.cron.AddFunc("@daily", h.SendReport)
	if err != nil {
		log.Printf("Failed to add cron job: %v", err)
		return
	}
	h.cron.Start()
	log.Println("Cron job started - Report will be sent daily")
}

func (h *CronHandler) Stop() {
	h.cron.Stop()
}

func (h *CronHandler) SendReport() {
	log.Println("Generating and sending report...")

	report, err := h.reportService.GenerateScraperReport()
	if err != nil {
		log.Printf("Failed to generate report: %v", err)
		return
	}

	if report == nil {
		log.Println("No new manhuas to report")
		return
	}

	err = os.WriteFile(ReportFileName, report.FileBuffer, 0644)
	if err != nil {
		log.Printf("Failed to write temp file: %v", err)
		return
	}
	defer os.Remove(ReportFileName) // Nettoyer après envoi

	file, err := os.Open(ReportFileName)
	if err != nil {
		log.Printf("Failed to open temp file: %v", err)
		return
	}
	defer file.Close()

	_, err = h.discord.ChannelFileSend(h.targetChannel, "scraper_commands.txt", file)
	if err != nil {
		log.Printf("Failed to send file: %v", err)
		return
	}

	log.Println("Report sent successfully")
}
