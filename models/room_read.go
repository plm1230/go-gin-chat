package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type RoomRead struct {
	gorm.Model
	ID        uint
	UserId    int `gorm:"index"`
	RoomId    int `gorm:"index"`
	LastMsgId int
	CreatedAt time.Time
	UpdatedAt time.Time
}

// GetUnreadCount 获取用户未读消息数量（排除自己发送的消息）
func GetUnreadCount(userId int, roomId int) int {
	var roomRead RoomRead
	result := ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&roomRead)

	var lastReadMsgId int
	// 记录不存在时，lastReadMsgId 保持为 0
	if result.Error == nil {
		lastReadMsgId = roomRead.LastMsgId
	} else if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// 只打印真正的错误，忽略记录不存在的错误
		return 0
	}

	var count int64
	ChatDB.Model(&Message{}).
		Where("room_id = ? AND id > ? AND to_user_id = 0 AND user_id != ?", roomId, lastReadMsgId, userId).
		Count(&count)

	return int(count)
}

// GetAllUnreadCounts 获取用户所有聊天室的未读消息数量
func GetAllUnreadCounts(userId int) map[int]int {
	result := make(map[int]int)

	for roomId := 1; roomId <= 6; roomId++ {
		result[roomId] = GetUnreadCount(userId, roomId)
	}

	return result
}

// MarkRoomAsRead 标记聊天室为已读
func MarkRoomAsRead(userId int, roomId int) {
	// 获取该房间最新的消息ID
	var lastMsg Message
	result := ChatDB.Where("room_id = ? AND to_user_id = 0", roomId).Order("id desc").First(&lastMsg)

	if result.Error != nil {
		// 如果没有消息记录，则无需标记
		return
	}

	var roomRead RoomRead
	result = ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&roomRead)

	if result.Error != nil {
		// 记录不存在是正常的，创建新记录
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			ChatDB.Create(&RoomRead{
				UserId:    userId,
				RoomId:    roomId,
				LastMsgId: int(lastMsg.ID),
			})
		}
	} else {
		// 更新记录
		roomRead.LastMsgId = int(lastMsg.ID)
		ChatDB.Save(&roomRead)
	}
}
