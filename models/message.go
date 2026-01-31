package models

import (
	"errors"
	"sort"
	"strconv"
	"time"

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
	IsRevoked bool       // 标记消息是否被撤回
	RevokedAt *time.Time // 撤回时间
	CreatedAt time.Time
	UpdatedAt time.Time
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

// RevokeMessage 撤回消息
func RevokeMessage(messageId, userId int) error {
	// 查询消息
	var message Message
	result := ChatDB.First(&message, messageId)
	if result.Error != nil {
		return result.Error
	}

	// 检查消息是否属于该用户
	if message.UserId != userId {
		return errors.New("无权限撤回此消息")
	}

	// 检查消息是否已被撤回
	if message.IsRevoked {
		return errors.New("消息已被撤回")
	}

	// 检查消息发送时间是否在2分钟内
	if time.Since(message.CreatedAt) > 2*time.Minute {
		return errors.New("消息发送超过2分钟，无法撤回")
	}

	// 更新消息状态
	now := time.Now()
	message.IsRevoked = true
	message.RevokedAt = &now
	result = ChatDB.Save(&message)
	return result.Error
}

// GetMessageById 根据ID获取消息
func GetMessageById(messageId int) (Message, error) {
	var message Message
	result := ChatDB.First(&message, messageId)
	return message, result.Error
}
