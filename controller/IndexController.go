package controller

import (
	"github.com/gin-gonic/gin"
	"go-gin-chat/services/helper"
	"go-gin-chat/services/message_service"
	"go-gin-chat/services/unread_service"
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
	uid := int(userInfo["uid"].(uint))
	unreadCounts := unread_service.GetAllUnreadCounts(uid)
	
	rooms := []map[string]interface{}{}
	for i := 1; i <= 6; i++ {
		unreadCount := unreadCounts[i]
		rooms = append(rooms, map[string]interface{}{
			"id":           i,
			"num":          primary.OnlineRoomUserCount(i),
			"unread_count": unreadCount,
		})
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
	uid := int(userInfo["uid"].(uint))
	roomIdInt, _ := strconv.Atoi(roomId)
	unread_service.ClearUnreadCount(uid, roomIdInt)
	
	msgList := message_service.GetLimitMsg(roomId, 0)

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
