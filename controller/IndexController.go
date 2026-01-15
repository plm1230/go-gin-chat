package controller

import (
	"go-gin-chat/services/helper"
	"go-gin-chat/services/message_service"
	"go-gin-chat/services/user_service"
	"go-gin-chat/ws/primary"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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
	uid := userInfo["uid"].(uint)

	rooms := []map[string]interface{}{
		{"id": 1, "num": primary.OnlineRoomUserCount(1), "unread": message_service.GetUnreadCount("1", int(uid))},
		{"id": 2, "num": primary.OnlineRoomUserCount(2), "unread": message_service.GetUnreadCount("2", int(uid))},
		{"id": 3, "num": primary.OnlineRoomUserCount(3), "unread": message_service.GetUnreadCount("3", int(uid))},
		{"id": 4, "num": primary.OnlineRoomUserCount(4), "unread": message_service.GetUnreadCount("4", int(uid))},
		{"id": 5, "num": primary.OnlineRoomUserCount(5), "unread": message_service.GetUnreadCount("5", int(uid))},
		{"id": 6, "num": primary.OnlineRoomUserCount(6), "unread": message_service.GetUnreadCount("6", int(uid))},
	}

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
	uid := userInfo["uid"].(uint)
	msgList := message_service.GetLimitMsg(roomId, 0)

	// 更新已读状态：无论是否有消息，都要更新已读状态
	if len(msgList) > 0 {
		lastMsgId := int(msgList[len(msgList)-1]["id"].(uint32))
		message_service.UpdateLastReadMessageId(roomId, int(uid), lastMsgId)
	} else {
		// 房间没有消息时，将lastReadMessageId设为0
		message_service.UpdateLastReadMessageId(roomId, int(uid), 0)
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

// 获取用户在所有房间的未读消息数量
func GetUnreadCounts(c *gin.Context) {
	userInfo := user_service.GetUserInfo(c)
	if len(userInfo) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"code": 401,
			"msg":  "未登录",
		})
		return
	}

	uid := userInfo["uid"].(uint)
	unreadCounts := make(map[string]int)

	for i := 1; i <= 6; i++ {
		roomId := strconv.Itoa(i)
		unreadCounts[roomId] = message_service.GetUnreadCount(roomId, int(uid))
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": unreadCounts,
	})
}
