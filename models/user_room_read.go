package models

import (
	"errors"
	"time"

	"gorm.io/gorm"
)

type UserRoomRead struct {
	gorm.Model
	ID        uint
	UserId    int `json:"user_id"`
	RoomId    int `json:"room_id"`
	LastMsgId int `json:"last_msg_id"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// GetUnreadCount 获取用户某个房间的未读消息数
func GetUnreadCount(userId int, roomId int) int {
	var userRoomRead UserRoomRead
	// 使用 Session 禁用日志输出
	result := ChatDB.Session(&gorm.Session{Logger: nil}).Where("user_id = ? AND room_id = ?", userId, roomId).First(&userRoomRead)

	var lastMsgId int
	// 静默处理 record not found 错误
	if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// 其他错误，返回0
		return 0
	}
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// 没有找到记录，说明用户从未进入过该房间，所有消息都是未读
		lastMsgId = 0
	} else {
		lastMsgId = userRoomRead.LastMsgId
	}

	// 统计未读消息数
	var count int64
	ChatDB.Model(&Message{}).Where("room_id = ? AND id > ? AND to_user_id = 0", roomId, lastMsgId).Count(&count)

	return int(count)
}

// GetAllUnreadCount 获取用户所有房间的未读消息数
func GetAllUnreadCount(userId int) map[int]int {
	result := make(map[int]int)
	for roomId := 1; roomId <= 6; roomId++ {
		result[roomId] = GetUnreadCount(userId, roomId)
	}
	return result
}

// MarkRoomAsRead 标记房间已读（更新最后读取的消息ID）
func MarkRoomAsRead(userId int, roomId int) {
	// 获取该房间最新的消息ID
	var lastMsg Message
	result := ChatDB.Where("room_id = ? AND to_user_id = 0", roomId).Order("id desc").First(&lastMsg)

	var lastMsgId int
	if result.Error != nil {
		lastMsgId = 0
	} else {
		lastMsgId = int(lastMsg.ID)
	}

	// 更新或创建用户读取记录
	var userRoomRead UserRoomRead
	result = ChatDB.Where("user_id = ? AND room_id = ?", userId, roomId).First(&userRoomRead)

	if result.Error != nil {
		// 创建新记录
		ChatDB.Create(&UserRoomRead{
			UserId:    userId,
			RoomId:    roomId,
			LastMsgId: lastMsgId,
		})
	} else {
		// 更新记录
		userRoomRead.LastMsgId = lastMsgId
		ChatDB.Save(&userRoomRead)
	}
}
