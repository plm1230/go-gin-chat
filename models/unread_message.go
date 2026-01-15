package models

import (
	"gorm.io/gorm"
	"time"
)

type UnreadMessage struct {
	gorm.Model
	ID        uint
	UserId    int
	RoomId    int
	Count     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func IncrementUnreadMessage(userId, roomId int) {
	now := time.Now()
	ChatDB.Exec(`
		INSERT INTO unread_messages (user_id, room_id, count, created_at, updated_at)
		VALUES (?, ?, 1, ?, ?)
		ON DUPLICATE KEY UPDATE
			count = IF(count < 99, count + 1, count),
			updated_at = ?
	`, userId, roomId, now, now, now)
}

func GetUnreadCount(userId, roomId int) int {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)
	if result.Error != nil {
		return 0
	}
	return unread.Count
}

func GetAllUnreadCounts(userId int) map[int]int {
	var unreads []UnreadMessage
	ChatDB.Where("user_id = ?", userId).Find(&unreads)
	
	result := make(map[int]int)
	for _, unread := range unreads {
		result[unread.RoomId] = unread.Count
	}
	return result
}

func ClearUnreadCount(userId, roomId int) {
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).Delete(&UnreadMessage{})
}

func ClearUserUnreadCount(userId int) {
	ChatDB.Where("user_id = ?", userId).Delete(&UnreadMessage{})
}
