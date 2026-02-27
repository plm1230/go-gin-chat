package message_service

import (
	"go-gin-chat/models"
	"gorm.io/gorm"
)

func GetLimitMsg(roomId string, offset int) []map[string]interface{} {
	return models.GetLimitMsg(roomId,offset)
}

func GetLimitPrivateMsg(uid, toUId string , offset int) []map[string]interface{} {
	return models.GetLimitPrivateMsg(uid, toUId,offset)
}

func RecallMessage(messageId int, userId int) error {
	return models.RecallMessage(messageId, userId)
}

func GetMessageById(messageId int) (models.Message, error) {
	return models.GetMessageById(messageId)
}

func IsRecallTimeExpired(messageId int) bool {
	m, err := models.GetMessageById(messageId)
	if err != nil {
		return true
	}
	return m.IsRecalled == 1
}

func IsMessageOwner(messageId int, userId int) bool {
	m, err := models.GetMessageById(messageId)
	if err != nil {
		return false
	}
	return m.UserId == userId
}

func CanRecallMessage(messageId int, userId int) (bool, string) {
	m, err := models.GetMessageById(messageId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return false, "消息不存在"
		}
		return false, "获取消息失败"
	}

	if m.UserId != userId {
		return false, "只能撤回自己发送的消息"
	}

	if m.IsRecalled == 1 {
		return false, "消息已被撤回"
	}

	return true, ""
}