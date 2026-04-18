-- 为messages表添加link_preview字段，用于存储链接预览信息
ALTER TABLE `messages` ADD COLUMN `link_preview` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci NULL COMMENT '链接预览信息(JSON格式)' AFTER `image_url`;
