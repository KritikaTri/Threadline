package chatbot

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/KritikaTri/streak/database"
	"github.com/KritikaTri/streak/models"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const ChatbotUsername = "ChatBot"

func CreateChatBotUser() error {
	var bot models.User
	err := database.DB.Where("username = ?", ChatbotUsername).First(&bot).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	password := os.Getenv("BOT_PASSWORD")
	if password == "" {
		password = uuid.NewString()
	}
	if len(password) > 72 {
		return fmt.Errorf("BOT_PASSWORD exceeds bcrypt's 72-byte limit")
	}
	bot.Username = ChatbotUsername
	bot.SetPassword(password)
	if err := database.DB.Create(&bot).Error; err != nil {
		return err
	}
	log.Println("ChatBot user created")
	return nil
}
