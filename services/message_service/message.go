package message_service

import "go-gin-chat/models"

func GetLimitMsg(roomId string, offset int) []map[string]interface{} {
	return models.GetLimitMsg(roomId,offset)
}

func GetLimitPrivateMsg(uid, toUId string , offset int) []map[string]interface{} {
	return models.GetLimitPrivateMsg(uid, toUId,offset)
}

// RevokeMessage 撤回消息服务
func RevokeMessage(messageId, userId int) error {
	return models.RevokeMessage(messageId, userId)
}

// GetMessageById 根据ID获取消息服务
func GetMessageById(messageId int) (models.Message, error) {
	return models.GetMessageById(messageId)
}