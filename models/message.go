package models

import (
	"gorm.io/gorm"
	"sort"
	"strconv"
	"time"
)

type Message struct {
	gorm.Model
	ID          uint
	UserId      int
	ToUserId    int
	RoomId      int
	Content     string
	ImageUrl    string
	IsWithdrawn bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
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

func GetLimitMsg(roomId string,offset int) []map[string]interface{} {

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

	if offset == 0{
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}

type WithdrawResult struct {
	Success bool
	Message string
	MsgId   uint
	RoomId  int
	ToUid   int
}

func WithdrawMessage(msgId uint, userId int) WithdrawResult {
	var m Message
	result := ChatDB.First(&m, msgId)
	if result.Error != nil {
		return WithdrawResult{Success: false, Message: "消息不存在"}
	}

	if m.UserId != userId {
		return WithdrawResult{Success: false, Message: "只能撤回自己的消息"}
	}

	if m.IsWithdrawn {
		return WithdrawResult{Success: false, Message: "消息已被撤回"}
	}

	now := time.Now()
	timeDiff := now.Sub(m.CreatedAt).Minutes()
	if timeDiff > 2 {
		return WithdrawResult{Success: false, Message: "消息发送超过2分钟，无法撤回"}
	}

	m.IsWithdrawn = true
	m.UpdatedAt = now
	ChatDB.Save(&m)

	return WithdrawResult{
		Success: true,
		Message: "消息已撤回",
		MsgId:   m.ID,
		RoomId:  m.RoomId,
		ToUid:   m.ToUserId,
	}
}

func GetLimitPrivateMsg(uid, toUId string,offset int) []map[string]interface{} {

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

	if offset == 0{
		sort.Slice(results, func(i, j int) bool {
			return results[i]["id"].(uint32) < results[j]["id"].(uint32)
		})
	}

	return results
}
