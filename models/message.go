package models

import (
	"sort"
	"strconv"
	"time"

	"go-gin-chat/services/helper"

	"gorm.io/gorm"
)

type Message struct {
	gorm.Model
	ID        uint
	UserId    int
	ToUserId  int
	RoomId    int
	Content   string
	ImageUrl  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type MessageReadStatus struct {
	ID                int
	UserId            int
	RoomId            int
	LastReadMessageId int
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

func (MessageReadStatus) TableName() string {
	return "message_read_status"
}

func SaveContent(value interface{}) Message {
	var m Message
	m.UserId = value.(map[string]interface{})["user_id"].(int)
	m.ToUserId = value.(map[string]interface{})["to_user_id"].(int)
	m.Content = value.(map[string]interface{})["content"].(string)

	roomIdStr := value.(map[string]interface{})["room_id"].(string)

	roomIdInt, _ := strconv.Atoi(roomIdStr)

	m.RoomId = roomIdInt

	if _, ok := value.(map[string]interface{})["image_url"]; ok {
		m.ImageUrl = value.(map[string]interface{})["image_url"].(string)
	}

	ChatDB.Create(&m)
	return m
}

func GetLimitMsg(roomId string, offset int) []map[string]interface{} {

	var results []map[string]interface{}
	ChatDB.Model(&Message{}).
		Select("messages.*, users.username ,users.avatar_id").
		Joins("INNER Join users on users.id = messages.user_id").
		Where("messages.room_id = " + roomId).
		Where("messages.to_user_id = 0").
		Order("messages.id desc").
		Offset(offset).
		Limit(100).
		Scan(&results)

	if offset == 0 {
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}

func GetLimitPrivateMsg(uid, toUId string, offset int) []map[string]interface{} {

	var results []map[string]interface{}
	ChatDB.Model(&Message{}).
		Select("messages.*, users.username ,users.avatar_id").
		Joins("INNER Join users on users.id = messages.user_id").
		Where("(" +
			"(" + "messages.user_id = " + uid + " and messages.to_user_id=" + toUId + ")" +
			" or " +
			"(" + "messages.user_id = " + toUId + " and messages.to_user_id=" + uid + ")" +
			")").
		Order("messages.id desc").
		Offset(offset).
		Limit(100).
		Scan(&results)

	if offset == 0 {
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}

// 获取未读消息数量
func GetUnreadCount(roomId string, userId int) int {
	var lastReadId int
	ChatDB.Model(&MessageReadStatus{}).
		Select("last_read_message_id").
		Where("user_id = ? AND room_id = ?", userId, roomId).
		Scan(&lastReadId)

	var unreadCount int64
	ChatDB.Model(&Message{}).
		Where("room_id = ? AND id > ? AND to_user_id = 0", roomId, lastReadId).
		Count(&unreadCount)

	return int(unreadCount)
}

// 更新最后读取的消息ID
func UpdateLastReadMessageId(roomId string, userId int, lastMsgId int) {
	var count int64
	ChatDB.Model(&MessageReadStatus{}).
		Where("user_id = ? AND room_id = ?", userId, roomId).
		Count(&count)

	if count > 0 {
		ChatDB.Model(&MessageReadStatus{}).
			Where("user_id = ? AND room_id = ?", userId, roomId).
			Update("last_read_message_id", lastMsgId)
	} else {
		status := MessageReadStatus{
			UserId:            userId,
			RoomId:            helper.StringToInt(roomId),
			LastReadMessageId: lastMsgId,
		}
		ChatDB.Create(&status)
	}
}
