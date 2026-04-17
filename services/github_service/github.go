package github_service

import (
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go-gin-chat/models"
	"go-gin-chat/services/session"
	"io/ioutil"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	githubAuthURL  = "https://github.com/login/oauth/authorize"
	githubTokenURL = "https://github.com/login/oauth/access_token"
	githubUserURL  = "https://api.github.com/user"
)

type GithubUser struct {
	ID        int64  `json:"id"`
	Login     string `json:"login"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Email     string `json:"email"`
}

func getGithubConfig() (clientID, clientSecret, redirectURL string) {
	clientID = viper.GetString("github.client_id")
	clientSecret = viper.GetString("github.client_secret")
	redirectURL = viper.GetString("github.redirect_url")
	return
}

func generateState() string {
	rand.Seed(time.Now().UnixNano())
	chars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	length := 32
	var b strings.Builder
	for i := 0; i < length; i++ {
		b.WriteRune(chars[rand.Intn(len(chars))])
	}
	return b.String()
}

func GithubLogin(c *gin.Context) {
	state := generateState()
	session.SetState(c, state)

	clientID, _, redirectURL := getGithubConfig()

	authURL := fmt.Sprintf(
		"%s?client_id=%s&redirect_uri=%s&state=%s&scope=user:email",
		githubAuthURL,
		clientID,
		url.QueryEscape(redirectURL),
		state,
	)

	c.Redirect(http.StatusFound, authURL)
}

func GithubCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	savedState := session.GetState(c)
	if state != savedState {
		c.Redirect(http.StatusFound, "/")
		return
	}

	token, err := getAccessToken(code)
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	githubUser, err := getGithubUser(token)
	if err != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	user := models.FindUserByGithubID(githubUser.ID)

	if user.ID == 0 {
		avatarID := "1"
		user = models.AddGithubUser(githubUser.ID, githubUser.Login, avatarID)
	} else {
		if user.Username != githubUser.Login {
			user.Username = githubUser.Login
			models.ChatDB.Save(&user)
		}
	}

	if user.ID > 0 {
		session.SaveAuthSession(c, string(strconv.Itoa(int(user.ID))))
		c.Redirect(http.StatusFound, "/home")
		return
	}

	c.Redirect(http.StatusFound, "/")
}

func getAccessToken(code string) (string, error) {
	clientID, clientSecret, redirectURL := getGithubConfig()

	data := url.Values{}
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("code", code)
	data.Set("redirect_uri", redirectURL)

	req, err := http.NewRequest("POST", githubTokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var result map[string]interface{}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return "", err
	}

	if token, ok := result["access_token"].(string); ok {
		return token, nil
	}

	return "", fmt.Errorf("failed to get access token")
}

func getGithubUser(token string) (*GithubUser, error) {
	req, err := http.NewRequest("GET", githubUserURL, nil)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/vnd.github.v3+json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var githubUser GithubUser
	err = json.Unmarshal(body, &githubUser)
	if err != nil {
		return nil, err
	}

	return &githubUser, nil
}
