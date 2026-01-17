ALTER TABLE `messages` ADD COLUMN `is_recall` TINYINT(1) DEFAULT 0 COMMENT '是否已撤回 0-否 1-是' AFTER `image_url`;
