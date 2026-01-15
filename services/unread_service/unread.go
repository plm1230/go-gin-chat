package unread_service

import "go-gin-chat/models"

func IncrementUnreadMessage(userId, roomId int) {
	models.IncrementUnreadMessage(userId, roomId)
}

func GetUnreadCount(userId, roomId int) int {
	return models.GetUnreadCount(userId, roomId)
}

func GetAllUnreadCounts(userId int) map[int]int {
	return models.GetAllUnreadCounts(userId)
}

func ClearUnreadCount(userId, roomId int) {
	models.ClearUnreadCount(userId, roomId)
}

func ClearUserUnreadCount(userId int) {
	models.ClearUserUnreadCount(userId)
}
