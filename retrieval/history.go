package retrieval

import (
	"github.com/KritikaTri/streak/models"
	"gorm.io/gorm"
)

// FetchRecentHistory returns up to limit of the most recent messages
// between userA and userB (either direction), oldest first, excluding the
// message identified by excludeID (pass 0 if it hasn't been persisted yet).
func FetchRecentHistory(db *gorm.DB, userA, userB string, excludeID uint, limit int) ([]models.Chat, error) {
	query := db.Where(`("from" = ? AND "to" = ?) OR ("from" = ? AND "to" = ?)`, userA, userB, userB, userA)
	if excludeID != 0 {
		query = query.Where("id <> ?", excludeID)
	}

	var rows []models.Chat
	if err := query.Order("id desc").Limit(limit).Find(&rows).Error; err != nil {
		return nil, err
	}

	for left, right := 0, len(rows)-1; left < right; left, right = left+1, right-1 {
		rows[left], rows[right] = rows[right], rows[left]
	}
	return rows, nil
}
