package controllers

import (
	"net/http"
	"strconv"

	"blog-backend/config"
	"blog-backend/models"

	"github.com/gin-gonic/gin"
)

// CreatePost 创建文章
func CreatePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var post models.Post
	
	if err := c.ShouldBindJSON(&post); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	post.UserID = userID.(uint)
	
	if err := config.DB.Create(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建文章失败"})
		return
	}
	
	// 加载关联的用户信息
	config.DB.Preload("User").First(&post, post.ID)
	
	c.JSON(http.StatusCreated, post)
}

// GetPosts 获取所有文章
func GetPosts(c *gin.Context) {
	var posts []models.Post
	
	config.DB.Preload("User").Find(&posts)
	
	c.JSON(http.StatusOK, posts)
}

// GetPost 获取单个文章详情
func GetPost(c *gin.Context) {
	postID, _ := strconv.Atoi(c.Param("id"))
	var post models.Post
	
	if err := config.DB.Preload("User").Preload("Comments.User").First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章未找到"})
		return
	}
	
	c.JSON(http.StatusOK, post)
}

// UpdatePost 更新文章
func UpdatePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	postID, _ := strconv.Atoi(c.Param("id"))
	
	var post models.Post
	if err := config.DB.First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章未找到"})
		return
	}
	
	// 检查文章作者是否为当前用户
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限修改此文章"})
		return
	}
	
	var updatedPost models.Post
	if err := c.ShouldBindJSON(&updatedPost); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// 只更新标题和内容
	post.Title = updatedPost.Title
	post.Content = updatedPost.Content
	
	if err := config.DB.Save(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新文章失败"})
		return
	}
	
	// 加载关联信息
	config.DB.Preload("User").Preload("Comments.User").First(&post, post.ID)
	
	c.JSON(http.StatusOK, post)
}

// DeletePost 删除文章
func DeletePost(c *gin.Context) {
	userID, _ := c.Get("user_id")
	postID, _ := strconv.Atoi(c.Param("id"))
	
	var post models.Post
	if err := config.DB.First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "文章未找到"})
		return
	}
	
	// 检查文章作者是否为当前用户
	if post.UserID != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限删除此文章"})
		return
	}
	
	if err := config.DB.Delete(&post).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文章失败"})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "文章删除成功"})
}