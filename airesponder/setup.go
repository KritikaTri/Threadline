package airesponder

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

// CreateAIUser seeds the AIUsername row (mirroring chatbot.CreateChatBotUser)
// so it's a normal, addable/searchable contact users can message directly to
// trigger a reply (see shouldRespond).
func CreateAIUser() error {
	var user models.User
	err := database.DB.Where("username = ?", AIUsername).First(&user).Error
	if err == nil {
		return nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}

	password := os.Getenv("AI_RESPONDER_PASSWORD")
	if password == "" {
		password = uuid.NewString()
	}
	if len(password) > 72 {
		return fmt.Errorf("AI_RESPONDER_PASSWORD exceeds bcrypt's 72-byte limit")
	}
	user.Username = AIUsername
	user.SetPassword(password)
	if err := database.DB.Create(&user).Error; err != nil {
		return err
	}
	log.Println("AI assistant user created")
	return nil
}
