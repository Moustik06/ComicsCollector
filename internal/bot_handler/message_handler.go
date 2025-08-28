package bot_handler

import (
	service "github.com/Moustik06/ComicsCollector/internal/services"
	"github.com/bwmarrin/discordgo"
	"log"
	"regexp"
	"strings"
)

type MessageHandler struct {
	sourceChannel string
	targetChannel string
	manhuaService *service.ManhuaService
}

func NewMessageHandler(sourceChannel, targetChannel string, manhuaService *service.ManhuaService) *MessageHandler {
	return &MessageHandler{
		sourceChannel: sourceChannel,
		targetChannel: targetChannel,
		manhuaService: manhuaService,
	}
}

func (h *MessageHandler) HandleMessage(s *discordgo.Session, m *discordgo.MessageCreate) {
	// Ignorer les messages du bot
	if m.Author.ID == s.State.User.ID {
		return
	}

	// Vérifier si le message vient du bon canal
	if m.ChannelID != h.sourceChannel {
		return
	}
	//Log le message
	log.Printf("Received message from %s: %s", m.Author.ID, m.Message.Content)
	// Extraire les liens valides
	links := h.extractValidLinks(m.Content)
	if len(links) == 0 {
		return
	}

	// Traiter chaque lien valide
	for _, link := range links {
		comicPath := h.extractComicPath(link)
		if comicPath != "" {
			err := h.manhuaService.AddUserManhua(m.Author.ID, comicPath)
			if err != nil {
				log.Printf("Failed to add manhua for user %s: %v", m.Author.ID, err)
				continue
			}
			log.Printf("Successfully added manhua %s for user %s", comicPath, m.Author.ID)
		}
	}
}

func (h *MessageHandler) extractValidLinks(content string) []string {
	re := regexp.MustCompile(`https?://(?:www\.)?colamanga\.com/manga-[a-z0-9]+/?`)
	return re.FindAllString(content, -1)
}

func (h *MessageHandler) extractComicPath(link string) string {
	re := regexp.MustCompile(`/manga-[a-z0-9]+/?`)
	if match := re.FindString(link); match != "" {
		return strings.TrimRight(match, "/")
	}
	return ""
}
