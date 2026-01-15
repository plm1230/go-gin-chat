# 未读消息计数红点功能

## 功能描述

为Go-Gin-Chat项目添加了未读消息计数红点功能，具体特性包括：

- 红点显示在聊天室图标的右上角
- 最大计数显示为99，超过99时显示为"99+"
- 用户一旦进入聊天室，就视为未读消息已读
- 支持实时获取未读消息数量的API接口

## 数据库变更

### 新增表结构

```sql
CREATE TABLE `message_read_status` (
  `id` int(11) UNSIGNED NOT NULL AUTO_INCREMENT,
  `user_id` int(11) NOT NULL COMMENT '用户ID',
  `room_id` int(11) NOT NULL COMMENT '房间ID',
  `last_read_message_id` int(11) NOT NULL DEFAULT 0 COMMENT '最后读取的消息ID',
  `created_at` datetime(0) NULL DEFAULT NULL,
  `updated_at` datetime(0) NULL DEFAULT NULL ON UPDATE CURRENT_TIMESTAMP(0),
  `deleted_at` datetime(0) NULL DEFAULT NULL,
  PRIMARY KEY (`id`),
  UNIQUE INDEX `idx_user_room`(`user_id`, `room_id`)
) ENGINE = InnoDB CHARACTER SET = utf8mb4 COLLATE = utf8mb4_general_ci;
```

### 初始化脚本

在 `sql/message_read_status.sql` 中提供了初始化表结构和测试数据的脚本。

## 代码修改

### 后端修改

1. **models/message.go** - 新增MessageReadStatus结构体和相关方法
   - `GetUnreadCount(roomId string, userId int) int` - 获取指定房间的未读消息数量
   - `UpdateLastReadMessageId(roomId string, userId int, lastMsgId int)` - 更新用户最后读取的消息ID

2. **services/helper/helper.go** - 新增StringToInt工具函数

3. **services/message_service/message.go** - 新增服务层方法
   - `GetUnreadCount(roomId string, userId int) int`
   - `UpdateLastReadMessageId(roomId string, userId int, lastMsgId int)`

4. **controller/IndexController.go** - 新增控制器方法
   - `Home()` - 传递未读消息数到前端模板
   - `Room()` - 用户进入聊天室时更新已读状态
   - `GetUnreadCounts()` - API接口，获取用户在所有房间的未读消息数量

5. **routes/route.go** - 注册API路由
   ```go
   authorized.GET("/unread-counts", controller.GetUnreadCounts)
   ```

### 前端修改

1. **static/stylesheets/style.css** - 新增红点样式
   - `.unread-badge` - 红点基础样式
   - `.unread-badge.show` - 显示红点
   - `.unread-badge.over-99::after` - 超过99条时显示"99+"

2. **views/index.html** - 模板中添加红点显示逻辑

## API接口

### 获取未读消息数量

**接口地址**: `GET /unread-counts`

**请求头**: 需要包含Session Cookie

**返回示例**:
```json
{
  "code": 0,
  "data": {
    "1": 5,
    "2": 0,
    "3": 12,
    "4": 0,
    "5": 99,
    "6": 150
  }
}
```

## 使用说明

1. 执行数据库脚本初始化表结构
   ```bash
   mysql -u username -p database_name < sql/message_read_status.sql
   ```

2. 编译并运行项目
   ```bash
   go build -o go-gin-chat.exe .
   ./go-gin-chat.exe
   ```

3. 用户登录后，首页会显示各房间的未读消息红点

4. 当用户进入某个聊天室后，该房间的未读消息会被标记为已读

5. 超过99条未读消息时，红点会显示为"99+"

## 实现原理

1. **已读状态追踪**: 通过`message_read_status`表记录每个用户在每个房间最后读取的消息ID

2. **未读计数计算**: 查询房间中ID大于用户最后读取的消息ID的消息数量

3. **自动标记已读**: 用户进入聊天室时，自动将该房间最后一条消息ID记录为用户的已读位置

4. **前端显示**: 使用CSS伪元素实现"99+"效果，通过模板渲染动态显示未读数量

## 注意事项

- 该功能需要用户登录后才能使用
- 私聊消息不显示未读红点
- 首次使用时需要执行数据库脚本创建表
- 未读计数是基于用户最后读取的消息ID计算的，不会记录每条消息的已读状态