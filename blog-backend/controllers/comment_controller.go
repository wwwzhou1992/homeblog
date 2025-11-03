package controllers

import (
	"net/http"
	"strconv"

	"blog-backend/config"
	"blog-backend/models"

	"github.com/gin-gonic/gin"
)

// CreateComment 创建评论
func CreateComment(c *gin.Context) {
	userID, _ := c.Get("user_id")
	postID, _ := strconv.Atoi(c.Param("id"))
	
	var comment models.Comment
	
	if err := c.ShouldBindJSON(&comment); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// 检查文章是否存在
	var post models.Post
	if err := config.DB.First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章未找到"})
		return
	}
	
	comment.UserID = userID.(uint)
	comment.PostID = uint(postID)
	
	if err := config.DB.Create(&comment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建评论失败"})
		return
	}
	
	// 加载关联的用户信息
	config.DB.Preload("User").First(&comment, comment.ID)
	
	c.JSON(http.StatusCreated, comment)
}

// GetComments 获取文章的所有评论
func GetComments(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	
	var comments []models.Comment
	
	if err := config.DB.Where("post_id = ?", postID).Preload("User").Find(&comments).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取评论失败"})
		return
	}
	
	c.JSON(http.StatusOK, comments)
}