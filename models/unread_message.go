package models

import (
	"gorm.io/gorm"
	"time"
)

type UnreadMessage struct {
	gorm.Model
	ID              uint
	UserId          int
	RoomId          int
	LastReadMsgId   uint
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func GetUnreadCount(userId int, roomId int) int {
	var unreads []UnreadMessage
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).Limit(1).Find(&unreads)

	var lastReadMsgId uint = 0
	if len(unreads) > 0 {
		lastReadMsgId = unreads[0].LastReadMsgId
	}

	var count int64
	ChatDB.Model(&Message{}).Where("room_id = ? AND id > ? AND to_user_id = 0 AND user_id != ?", roomId, lastReadMsgId, userId).Count(&count)

	result := int(count)
	if result > 99 {
		return 99
	}
	return result
}

func GetUnreadCountForAllRooms(userId int) map[int]int {
	result := make(map[int]int)
	for roomId := 1; roomId <= 6; roomId++ {
		result[roomId] = GetUnreadCount(userId, roomId)
	}
	return result
}

func UpdateLastReadMsgId(userId int, roomId int, lastReadMsgId uint) {
	var unreads []UnreadMessage
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).Limit(1).Find(&unreads)

	if len(unreads) == 0 {
		unread := UnreadMessage{
			UserId:        userId,
			RoomId:        roomId,
			LastReadMsgId: lastReadMsgId,
		}
		ChatDB.Create(&unread)
	} else {
		if lastReadMsgId > unreads[0].LastReadMsgId {
			unreads[0].LastReadMsgId = lastReadMsgId
			ChatDB.Save(&unreads[0])
		}
	}
}

func ClearUnread(userId int, roomId int) {
	var maxMsg Message
	err := ChatDB.Model(&Message{}).Where("room_id = ? AND to_user_id = 0", roomId).Order("id desc").First(&maxMsg).Error
	if err != nil {
		UpdateLastReadMsgId(userId, roomId, 0)
	} else {
		UpdateLastReadMsgId(userId, roomId, maxMsg.ID)
	}
}
