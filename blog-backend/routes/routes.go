package routes

import (
	"blog-backend/controllers"
	"blog-backend/utils"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	// 用户相关路由
	router.POST("/register", controllers.Register)
	router.POST("/login", controllers.Login)

	// 需要认证的路由组
	auth := router.Group("/")
	auth.Use(utils.AuthMiddleware())
	{
		// 文章相关路由
		auth.POST("/posts", controllers.CreatePost)
		auth.GET("/posts", controllers.GetPosts)
		auth.GET("/posts/:id", controllers.GetPost)
		auth.PUT("/posts/:id", controllers.UpdatePost)
		auth.DELETE("/posts/:id", controllers.DeletePost)

		// 评论相关路由
		auth.POST("/posts/:id/comments", controllers.CreateComment)
		auth.GET("/posts/:id/comments", controllers.GetComments)
	}
}