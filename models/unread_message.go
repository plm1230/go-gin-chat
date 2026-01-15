package models

import (
	"time"

	"gorm.io/gorm"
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

func IncrementUnreadCount(userId, roomId int) {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)

	if result.Error == gorm.ErrRecordNotFound {
		ChatDB.Create(&UnreadMessage{
			UserId: userId,
			RoomId: roomId,
			Count:  1,
		})
	} else {
		ChatDB.Model(&unread).Update("count", unread.Count+1)
	}
}

func ClearUnreadCount(userId, roomId int) {
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).Delete(&UnreadMessage{})
}

func GetUnreadCount(userId, roomId int) int {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)

	if result.Error == gorm.ErrRecordNotFound {
		return 0
	}

	if unread.Count > 99 {
		return 99
	}
	return unread.Count
}

func GetAllUnreadCounts(userId int) map[int]int {
	var unreads []UnreadMessage
	ChatDB.Where("user_id = ?", userId).Find(&unreads)

	result := make(map[int]int)
	for _, unread := range unreads {
		count := unread.Count
		if count > 99 {
			count = 99
		}
		result[unread.RoomId] = count
	}
	return result
}

func IncrementUnreadCountForRoom(roomId, senderUserId int) {
	var users []User
	ChatDB.Where("id != ?", senderUserId).Find(&users)

	for _, user := range users {
		IncrementUnreadCount(int(user.ID), roomId)
	}
}
