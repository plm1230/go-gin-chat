package models

import (
	"gorm.io/gorm"
)

type UnreadMessage struct {
	gorm.Model
	ID            uint
	UserId        int  `gorm:"uniqueIndex:idx_user_room"`
	RoomId        int  `gorm:"uniqueIndex:idx_user_room"`
	LastSeenMsgId uint `gorm:"default:0"`
}

func InitUnreadMessage() {
	ChatDB.AutoMigrate(&UnreadMessage{})
}

func InitUserUnreadCounts(userId int) {
	for roomId := 1; roomId <= 6; roomId++ {
		var unread UnreadMessage
		result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)
		
		if result.Error == gorm.ErrRecordNotFound {
			maxMsgId := GetMaxMsgId(roomId)
			ChatDB.Create(&UnreadMessage{
				UserId:        userId,
				RoomId:        roomId,
				LastSeenMsgId: maxMsgId,
			})
		}
	}
}

func GetMaxMsgId(roomId int) uint {
	var message Message
	result := ChatDB.Where("room_id = ? AND to_user_id = 0", roomId).Order("id desc").First(&message)
	if result.Error != nil {
		return 0
	}
	return message.ID
}

func UpdateLastSeenMsgId(userId, roomId int, lastSeenMsgId uint) {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)
	
	if result.Error == gorm.ErrRecordNotFound {
		ChatDB.Create(&UnreadMessage{
			UserId:        userId,
			RoomId:        roomId,
			LastSeenMsgId: lastSeenMsgId,
		})
	} else {
		ChatDB.Model(&unread).Update("last_seen_msg_id", lastSeenMsgId)
	}
}

func GetUnreadCount(userId, roomId int) int {
	var unread UnreadMessage
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&unread)
	
	if result.Error == gorm.ErrRecordNotFound {
		return 0
	}
	
	var count int64
	ChatDB.Model(&Message{}).Where("room_id = ? AND to_user_id = 0 AND id > ? AND user_id != ?", roomId, unread.LastSeenMsgId, userId).Count(&count)
	
	if count > 99 {
		return 99
	}
	return int(count)
}

func GetAllUnreadCounts(userId int) map[int]int {
	counts := make(map[int]int)
	for roomId := 1; roomId <= 6; roomId++ {
		counts[roomId] = GetUnreadCount(userId, roomId)
	}
	return counts
}
