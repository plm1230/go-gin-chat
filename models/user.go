package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	ID        uint
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	AvatarId  string    `json:"avatar_id"`
	CreatedAt time.Time `time_format:"2006-01-02 15:04:05"`
	UpdatedAt time.Time `time_format:"2006-01-02 15:04:05"`
}

type Follow struct {
	gorm.Model
	FollowerId  uint      `json:"follower_id"`
	FollowingId uint      `json:"following_id"`
	CreatedAt   time.Time `time_format:"2006-01-02 15:04:05"`
	UpdatedAt   time.Time `time_format:"2006-01-02 15:04:05"`
}

func AddUser(value interface{}) User {
	var u User
	u.Username = value.(map[string]interface{})["username"].(string)
	u.Password = value.(map[string]interface{})["password"].(string)
	u.AvatarId = value.(map[string]interface{})["avatar_id"].(string)
	ChatDB.Create(&u)
	return u
}

func SaveAvatarId(AvatarId string, u User) User {
	u.AvatarId = AvatarId
	ChatDB.Save(&u)
	return u
}

func FindUserByField(field, value string) User {
	var u User

	if field == "id" || field == "username" {
		ChatDB.Where(field+" = ?", value).First(&u)
	}

	return u
}

func GetOnlineUserList(uids []float64) []map[string]interface{} {
	var results []map[string]interface{}
	ChatDB.Where("id IN ?", uids).Find(&results)

	return results
}

func FollowUser(followerId, followingId uint) error {
	follow := Follow{FollowerId: followerId, FollowingId: followingId}
	return ChatDB.Create(&follow).Error
}

func UnfollowUser(followerId, followingId uint) error {
	return ChatDB.Where("follower_id = ? AND following_id = ?", followerId, followingId).Delete(&Follow{}).Error
}

func IsFollowing(followerId, followingId uint) bool {
	var count int64
	ChatDB.Model(&Follow{}).Where("follower_id = ? AND following_id = ?", followerId, followingId).Count(&count)
	return count > 0
}

func GetFollowingList(followerId uint) []map[string]interface{} {
	var results []map[string]interface{}
	ChatDB.Table("follows").
		Select("users.id, users.username, users.avatar_id").
		Joins("JOIN users ON users.id = follows.following_id").
		Where("follows.follower_id = ?", followerId).
		Scan(&results)
	return results
}
