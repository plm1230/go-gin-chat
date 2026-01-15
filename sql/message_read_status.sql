-- 创建message_read_status表（如果不存在）
DROP TABLE IF EXISTS `message_read_status`;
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

-- 插入测试数据（用户1在各房间的已读状态）
INSERT INTO `message_read_status` (`user_id`, `room_id`, `last_read_message_id`, `created_at`, `updated_at`) VALUES
(1, 1, 0, NOW(), NOW()),
(1, 2, 0, NOW(), NOW()),
(1, 3, 0, NOW(), NOW()),
(1, 4, 0, NOW(), NOW()),
(1, 5, 0, NOW(), NOW()),
(1, 6, 0, NOW(), NOW());

-- 插入测试数据（用户2在各房间的已读状态）
INSERT INTO `message_read_status` (`user_id`, `room_id`, `last_read_message_id`, `created_at`, `updated_at`) VALUES
(2, 1, 0, NOW(), NOW()),
(2, 2, 0, NOW(), NOW()),
(2, 3, 0, NOW(), NOW()),
(2, 4, 0, NOW(), NOW()),
(2, 5, 0, NOW(), NOW()),
(2, 6, 0, NOW(), NOW());