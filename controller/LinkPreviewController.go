package controller

import (
	"net/http"

	"go-gin-chat/services/link_preview"

	"github.com/gin-gonic/gin"
)

func GetLinkPreview(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "URL参数不能为空",
		})
		return
	}

	preview, err := link_preview.GetLinkPreview(url)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": preview,
	})
}
