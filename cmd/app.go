package cmd

import (
	"github.com/Moustik06/ComicsCollector/internal/bot_handler"
	"github.com/Moustik06/ComicsCollector/internal/models"
	repository "github.com/Moustik06/ComicsCollector/internal/repositories"
	service "github.com/Moustik06/ComicsCollector/internal/services"
	"github.com/bwmarrin/discordgo"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"log"
	"os"
	"os/signal"
	"sync"
)

type App struct {
	db             *gorm.DB
	token          string
	discord        *discordgo.Session
	ManhuaService  *service.ManhuaService
	ReportService  *service.ReportService
	messageHandler *bot_handler.MessageHandler
	cronHandler    *bot_handler.CronHandler
}

const (
	sourceChannel = "1373921412087152690"
	targetChannel = "1336340098387542026"
)

var (
	app  *App
	once sync.Once
)

func GetApp() *App {
	once.Do(func() {
		var err error
		app, err = newApp()
		if err != nil {
			log.Fatalf("Failed to initialize app: %v", err)
		}
	})
	return app
}

func newApp() (*App, error) {
	db := initDB()
	token := os.Getenv("TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN is not set")
	}
	manhuaRepo := repository.NewManhuaRepository(db)
	userRepo := repository.NewUserRepository(db)
	userManhuaRepo := repository.NewUserManhuaRepository(db)

	manhuaService := service.NewManhuaService(
		manhuaRepo,
		userRepo,
		userManhuaRepo,
		db,
	)
	reportService := service.NewReportService(manhuaRepo)

	messageHandler := bot_handler.NewMessageHandler(
		sourceChannel,
		targetChannel,
		manhuaService,
	)

	return &App{
		db:             db,
		token:          token,
		ManhuaService:  manhuaService,
		ReportService:  reportService,
		messageHandler: messageHandler,
	}, nil
}

func (app *App) Run() {

	ds, err := discordgo.New("Bot " + app.token)
	ds.Identify.Intents = discordgo.MakeIntent(discordgo.IntentsGuildMessages | discordgo.IntentsMessageContent)
	ds.Identify.Presence = discordgo.GatewayStatusUpdate{
		Game: discordgo.Activity{
			Name: "******* Request",
			Type: discordgo.ActivityTypeWatching,
		},
	}

	if err != nil {
		log.Fatalf("Failed to create ds session: %v", err)
	}
	app.discord = ds
	app.cronHandler = bot_handler.NewCronHandler(ds, targetChannel, app.ReportService)
	ds.AddHandler(app.messageHandler.HandleMessage)
	err = ds.Open()
	if err != nil {
		log.Fatalf("Failed to open ds connection: %v", err)
	}

	defer ds.Close()
	app.cronHandler.Start()
	defer app.cronHandler.Stop()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	log.Println("Connected as ", ds.State.User.Username)
	log.Println("----------------------")
	log.Println("Starting logs")
	log.Println("Press CTRL+C to exit")
	<-stop
}

func initDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("requestDB.db"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// Auto-migration
	db.AutoMigrate(&models.User{}, &models.Manhua{}, &models.UserManhua{})
	return db
}
