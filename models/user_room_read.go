package models

import (
	"gorm.io/gorm"
	"time"
)

type UserRoomRead struct {
	gorm.Model
	ID            uint
	UserId        int
	RoomId        int
	LastReadMsgId uint
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func GetUserRoomRead(userId, roomId int) UserRoomRead {
	var urr UserRoomRead
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&urr)
	return urr
}

func UpdateUserRoomRead(userId, roomId int, lastReadMsgId uint) {
	var urr UserRoomRead
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&urr)
	if result.Error == gorm.ErrRecordNotFound || urr.ID == 0 {
		ChatDB.Create(&UserRoomRead{
			UserId:        userId,
			RoomId:        roomId,
			LastReadMsgId: lastReadMsgId,
		})
	} else {
		urr.LastReadMsgId = lastReadMsgId
		ChatDB.Save(&urr)
	}
}

func GetUnreadCount(userId, roomId int) int64 {
	var count int64
	var urr UserRoomRead
	ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&urr)

	query := ChatDB.Model(&Message{}).Where("room_id = ? AND to_user_id = 0 AND user_id != ?", roomId, userId)
	if urr.ID != 0 {
		query = query.Where("id > ?", urr.LastReadMsgId)
	}
	query.Count(&count)
	return count
}

func GetMaxMsgId(roomId int) uint {
	var msg Message
	ChatDB.Where("room_id = ?", roomId).Order("id desc").First(&msg)
	return msg.ID
}
