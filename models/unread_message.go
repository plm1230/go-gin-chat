package models

import (
	"errors"
	"gorm.io/gorm"
	"time"
)

type UnreadMessage struct {
	gorm.Model
	ID        uint
	UserId    int
	RoomId    int
	LastMsgId int
	Count     int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func GetUnreadCount(userId, roomId int) int {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)
	if result.Error != nil {
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			// 只有真正的错误才记录
		}
		return 0
	}
	if unread.Count > 99 {
		return 99
	}
	return unread.Count
}

func GetAllUnreadCount(userId int) map[int]int {
	var unreads []UnreadMessage
	result := ChatDB.Where("user_id = ?", userId).Find(&unreads)
	if result.Error != nil {
		return make(map[int]int)
	}

	unreadMap := make(map[int]int)
	for _, unread := range unreads {
		if unread.Count > 99 {
			unreadMap[unread.RoomId] = 99
		} else {
			unreadMap[unread.RoomId] = unread.Count
		}
	}
	return unreadMap
}

func IncrementUnreadCount(roomId int, excludeUserId int) {
	var unreads []UnreadMessage
	ChatDB.Where("room_id = ? AND user_id != ?", roomId, excludeUserId).Find(&unreads)

	for _, unread := range unreads {
		ChatDB.Model(&unread).Update("count", gorm.Expr("count + ?", 1))
	}
}

func CreateOrUpdateUnread(userId, roomId int) {
	unread := UnreadMessage{
		UserId: userId,
		RoomId: roomId,
		Count:  0,
	}
	ChatDB.Where(UnreadMessage{UserId: userId, RoomId: roomId}).FirstOrCreate(&unread)
}

func ClearUnreadCount(userId, roomId int) {
	ChatDB.Model(&UnreadMessage{}).Where("user_id = ? AND room_id = ?", userId, roomId).Update("count", 0)
}

func InitUserUnread(userId int) {
	for roomId := 1; roomId <= 6; roomId++ {
		CreateOrUpdateUnread(userId, roomId)
	}
}
