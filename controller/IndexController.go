package controller

import (
	"github.com/gin-gonic/gin"
	"go-gin-chat/models"
	"go-gin-chat/services/helper"
	"go-gin-chat/services/message_service"
	"go-gin-chat/services/user_service"
	"go-gin-chat/ws/primary"
	"net/http"
	"strconv"
)

func Index(c *gin.Context) {
	// 已登录跳转room界面，多页面应该考虑放在中间件实现
	userInfo := user_service.GetUserInfo(c)
	if len(userInfo) > 0 {
		c.Redirect(http.StatusFound, "/home")
		return
	}

	OnlineUserCount := primary.OnlineUserCount()

	c.HTML(http.StatusOK, "login.html", gin.H{
		"OnlineUserCount": OnlineUserCount,
	})
}

func Login(c *gin.Context) {
	user_service.Login(c)
}

func Logout(c *gin.Context) {
	user_service.Logout(c)
}

func Home(c *gin.Context) {
	userInfo := user_service.GetUserInfo(c)

	// 获取用户未读消息数量
	var unreadCounts map[int]int
	if uid, ok := userInfo["uid"]; ok && uid != nil {
		unreadCounts = models.GetAllUnreadCounts(int(uid.(uint)))
	} else {
		unreadCounts = map[int]int{1: 0, 2: 0, 3: 0, 4: 0, 5: 0, 6: 0}
	}

	rooms := []map[string]interface{}{
		{"id": 1, "num": primary.OnlineRoomUserCount(1), "unread": unreadCounts[1]},
		{"id": 2, "num": primary.OnlineRoomUserCount(2), "unread": unreadCounts[2]},
		{"id": 3, "num": primary.OnlineRoomUserCount(3), "unread": unreadCounts[3]},
		{"id": 4, "num": primary.OnlineRoomUserCount(4), "unread": unreadCounts[4]},
		{"id": 5, "num": primary.OnlineRoomUserCount(5), "unread": unreadCounts[5]},
		{"id": 6, "num": primary.OnlineRoomUserCount(6), "unread": unreadCounts[6]},
	}

	// 禁用缓存，确保浏览器回退时重新加载页面
	c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Header("Pragma", "no-cache")
	c.Header("Expires", "0")

	c.HTML(http.StatusOK, "index.html", gin.H{
		"rooms":     rooms,
		"user_info": userInfo,
	})
}

func Room(c *gin.Context) {
	roomId := c.Param("room_id")

	rooms := []string{"1", "2", "3", "4", "5", "6"}

	if !helper.InArray(roomId, rooms) {
		c.Redirect(http.StatusFound, "/room/1")
		return
	}

	userInfo := user_service.GetUserInfo(c)
	msgList := message_service.GetLimitMsg(roomId, 0)

	// 标记聊天室为已读
	if uid, ok := userInfo["uid"]; ok && uid != nil {
		roomIdInt, _ := strconv.Atoi(roomId)
		models.MarkRoomAsRead(int(uid.(uint)), roomIdInt)
	}

	c.HTML(http.StatusOK, "room.html", gin.H{
		"user_info":      userInfo,
		"msg_list":       msgList,
		"msg_list_count": len(msgList),
		"room_id":        roomId,
	})
}

func PrivateChat(c *gin.Context) {

	roomId := c.Query("room_id")
	toUid := c.Query("uid")

	userInfo := user_service.GetUserInfo(c)

	uid := strconv.Itoa(int(userInfo["uid"].(uint)))

	msgList := message_service.GetLimitPrivateMsg(uid, toUid, 0)

	c.HTML(http.StatusOK, "private_chat.html", gin.H{
		"user_info": userInfo,
		"msg_list":  msgList,
		"room_id":   roomId,
	})
}

func Pagination(c *gin.Context) {
	roomId := c.Query("room_id")
	toUid := c.Query("uid")
	offset := c.Query("offset")
	offsetInt, e := strconv.Atoi(offset)
	if e != nil || offsetInt <= 0 {
		offsetInt = 0
	}

	rooms := []string{"1", "2", "3", "4", "5", "6"}

	if !helper.InArray(roomId, rooms) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": map[string]interface{}{
				"list": nil,
			},
		})
		return
	}

	msgList := []map[string]interface{}{}
	if toUid != "" {
		userInfo := user_service.GetUserInfo(c)

		uid := strconv.Itoa(int(userInfo["uid"].(uint)))

		msgList = message_service.GetLimitPrivateMsg(uid, toUid, offsetInt)
	} else {
		msgList = message_service.GetLimitMsg(roomId, offsetInt)
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": map[string]interface{}{
			"list": msgList,
		},
	})
}
