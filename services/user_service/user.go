package user_service

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"go-gin-chat/models"
	"go-gin-chat/services/github_oauth"
	"go-gin-chat/services/helper"
	"go-gin-chat/services/session"
	"go-gin-chat/services/validator"
)

func Login(c *gin.Context) {

	username := c.PostForm("username")
	pwd := c.PostForm("password")
	avatarId := c.PostForm("avatar_id")

	var u validator.User

	u.Username = username
	u.Password = pwd
	u.AvatarId = avatarId

	if err := c.ShouldBind(&u); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 5000,"msg": err.Error()})
		return
	}

	user := models.FindUserByField("username", username)
	userInfo := user
	md5Pwd := helper.Md5Encrypt(pwd)

	if userInfo.ID > 0 {
		// json 用户存在
		// 验证密码
		if userInfo.Password != md5Pwd {
			c.JSON(http.StatusOK, gin.H{
				"code": 5000,
				"msg":  "密码错误",
			})
			return
		}

		models.SaveAvatarId(avatarId,user)

	} else {
		// 新用户
		userInfo = models.AddUser(map[string]interface{}{
			"username": username,
			"password": md5Pwd,
			"avatar_id": avatarId,
		})
	}

	if userInfo.ID > 0 {
		session.SaveAuthSession(c, string(strconv.Itoa(int(userInfo.ID))))
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
		})
		return
	} else {
		c.JSON(http.StatusOK, gin.H{
			"code": 5001,
			"msg":  "系统错误",
		})
		return
	}
}

func GitHubLogin(c *gin.Context) {
	githubOAuth := github_oauth.NewGitHubOAuth()
	state := helper.GenerateRandomString(16)
	c.SetCookie("oauth_state", state, 3600, "/", "", false, true)
	authURL := githubOAuth.GetAuthURL(state)
	c.Redirect(http.StatusFound, authURL)
}

func GitHubCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	storedState, err := c.Cookie("oauth_state")
	if err != nil || state != storedState {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": 5000,
			"msg":  "Invalid state parameter",
		})
		return
	}

	c.SetCookie("oauth_state", "", -1, "/", "", false, true)

	githubOAuth := github_oauth.NewGitHubOAuth()
	tokenResp, err := githubOAuth.ExchangeCodeForToken(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 5000,
			"msg":  fmt.Sprintf("Failed to exchange code: %v", err),
		})
		return
	}

	userInfo, err := githubOAuth.GetUserInfo(tokenResp.AccessToken)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 5000,
			"msg":  fmt.Sprintf("Failed to get user info: %v", err),
		})
		return
	}

	user := models.FindUserByGitHubID(userInfo.ID)
	var userInfoResp models.User
	if user.ID > 0 {
		userInfoResp = models.UpdateGitHubUser(user, map[string]interface{}{
			"username":        getUsername(userInfo),
			"github_username": userInfo.Login,
			"avatar_url":      userInfo.AvatarURL,
		})
	} else {
		userInfoResp = models.AddGitHubUser(map[string]interface{}{
			"username":        getUsername(userInfo),
			"github_id":       userInfo.ID,
			"github_username": userInfo.Login,
			"avatar_url":      userInfo.AvatarURL,
		})
	}

	if userInfoResp.ID > 0 {
		session.SaveAuthSession(c, string(strconv.Itoa(int(userInfoResp.ID))))
		c.Redirect(http.StatusFound, "/home")
		return
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": 5001,
			"msg":  "Failed to create or update user",
		})
		return
	}
}

func getUsername(userInfo *github_oauth.GitHubUser) string {
	if userInfo.Name != "" {
		return userInfo.Name
	}
	return userInfo.Login
}

func GetUserInfo(c *gin.Context) map[string]interface{} {
	return session.GetSessionUserInfo(c)
}

func Logout(c *gin.Context)  {
	session.ClearAuthSession(c)
	c.Redirect(http.StatusFound,"/")
	return
}