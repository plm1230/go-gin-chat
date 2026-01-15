package message_service

import "go-gin-chat/models"

func GetLimitMsg(roomId string, offset int) []map[string]interface{} {
	return models.GetLimitMsg(roomId,offset)
}

func GetLimitPrivateMsg(uid, toUId string , offset int) []map[string]interface{} {
	return models.GetLimitPrivateMsg(uid, toUId,offset)
}

func GetUnreadCount(roomId string, userId int) int {
	return models.GetUnreadCount(roomId, userId)
}

func UpdateLastReadMessageId(roomId string, userId int, lastMsgId int) {
	models.UpdateLastReadMessageId(roomId, userId, lastMsgId)
}