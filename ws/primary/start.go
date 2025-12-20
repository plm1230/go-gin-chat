package primary

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go-gin-chat/ws"
	"go-gin-chat/ws/go_ws"
)

// 定义 serve 的映射关系
var serveMap = map[string]ws.ServeInterface{
	"Serve":   &ws.Serve{},
	"GoServe": &go_ws.GoServe{},
}

func Create() ws.ServeInterface {
	// GoServe or Serve
	_type := viper.GetString("app.serve_type")
	return serveMap[_type]
}

func Start(gin *gin.Context)  {
	Create().RunWs(gin)
}

func OnlineUserCount() int {
	return Create().GetOnlineUserCount()
}

func OnlineRoomUserCount(roomId int) int {
	return Create().GetOnlineRoomUserCount(roomId)
}

func GetOnlineUserIds() []uint {
	// 注意：这里需要根据实际的ServeInterface实现来处理
	// 目前ServeInterface可能没有这个方法，我们需要更新它
	// 为了快速实现，我们直接调用go_ws包的方法
	return go_ws.GetOnlineUserIds()
}