package controller

import (
	"go-gin-chat/services/message_service"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// RevokeMessageController 处理消息撤回请求
func RevokeMessageController(c *gin.Context) {
	// 记录请求信息
	log.Printf("收到撤回消息请求")
	
	// 获取消息ID
	messageIdStr := c.PostForm("message_id")
	if messageIdStr == "" {
		log.Printf("消息ID为空")
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  -1,
			"message": "消息ID不能为空",
		})
		return
	}

	messageId, err := strconv.Atoi(messageIdStr)
	if err != nil {
		log.Printf("消息ID格式错误: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  -1,
			"message": "消息ID格式错误",
		})
		return
	}

	// 获取用户ID
	userIdStr := c.PostForm("user_id")
	if userIdStr == "" {
		log.Printf("用户ID为空")
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  -1,
			"message": "用户ID不能为空",
		})
		return
	}

	userId, err := strconv.Atoi(userIdStr)
	if err != nil {
		log.Printf("用户ID格式错误: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  -1,
			"message": "用户ID格式错误",
		})
		return
	}

	log.Printf("尝试撤回消息 - 消息ID: %d, 用户ID: %d", messageId, userId)

	// 调用服务层撤回消息
	err = message_service.RevokeMessage(messageId, userId)
	if err != nil {
		log.Printf("撤回消息失败: %v", err)
		c.JSON(http.StatusOK, gin.H{
			"status":  -1,
			"message": err.Error(),
		})
		return
	}

	// 获取撤回后的消息信息
	message, err := message_service.GetMessageById(messageId)
	if err != nil {
		log.Printf("获取撤回消息信息失败: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  -1,
			"message": "获取撤回消息信息失败",
		})
		return
	}

	log.Printf("消息撤回成功 - 消息ID: %d", messageId)

	c.JSON(http.StatusOK, gin.H{
		"status":  0,
		"message": "消息撤回成功",
		"data": gin.H{
			"message_id": message.ID,
			"room_id":    message.RoomId,
			"to_user_id": message.ToUserId,
			"revoked_at": message.RevokedAt,
		},
	})
}