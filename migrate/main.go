package main

import (
	"bytes"
	"fmt"
	"log"

	"github.com/spf13/viper"
	"go-gin-chat/conf"
	"go-gin-chat/models"
)

func main() {
	// 初始化配置
	viper.SetConfigType("json")
	if err := viper.ReadConfig(bytes.NewBuffer(conf.AppJsonConfig)); err != nil {
		log.Fatal("读取配置文件失败:", err)
	}

	// 初始化数据库连接
	models.InitDB()

	// 执行迁移
	err := migrateMessageTable()
	if err != nil {
		log.Fatal("数据库迁移失败:", err)
	}

	fmt.Println("数据库迁移成功完成!")
}

func migrateMessageTable() error {
	db := models.ChatDB

	// 检查 is_revoked 字段是否存在
	var columnExists bool
	err := db.Raw(`
		SELECT COUNT(*) > 0 
		FROM information_schema.columns 
		WHERE table_schema = DATABASE() 
		AND table_name = 'messages' 
		AND column_name = 'is_revoked'
	`).Scan(&columnExists).Error

	if err != nil {
		return fmt.Errorf("检查 is_revoked 字段失败: %v", err)
	}

	// 如果字段不存在，则添加
	if !columnExists {
		err = db.Exec("ALTER TABLE messages ADD COLUMN is_revoked BOOLEAN DEFAULT FALSE COMMENT '消息是否被撤回'").Error
		if err != nil {
			return fmt.Errorf("添加 is_revoked 字段失败: %v", err)
		}
		fmt.Println("成功添加 is_revoked 字段")
	} else {
		fmt.Println("is_revoked 字段已存在，跳过添加")
	}

	// 检查 revoked_at 字段是否存在
	err = db.Raw(`
		SELECT COUNT(*) > 0 
		FROM information_schema.columns 
		WHERE table_schema = DATABASE() 
		AND table_name = 'messages' 
		AND column_name = 'revoked_at'
	`).Scan(&columnExists).Error

	if err != nil {
		return fmt.Errorf("检查 revoked_at 字段失败: %v", err)
	}

	// 如果字段不存在，则添加
	if !columnExists {
		err = db.Exec("ALTER TABLE messages ADD COLUMN revoked_at TIMESTAMP NULL COMMENT '撤回时间'").Error
		if err != nil {
			return fmt.Errorf("添加 revoked_at 字段失败: %v", err)
		}
		fmt.Println("成功添加 revoked_at 字段")
	} else {
		fmt.Println("revoked_at 字段已存在，跳过添加")
	}

	return nil
}