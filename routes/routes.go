package routes

import (
	"blog-api/controllers"
	"blog-api/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	router.POST("/register", controllers.Register)
	router.POST("/login", controllers.Login)

	blogs := router.Group("/blogs")
	blogs.Use(middleware.AuthMiddleware())
	{
		blogs.POST("/", controllers.CreateBlog)
		blogs.GET("/", controllers.GetBlogs)
		blogs.GET("/:id", controllers.GetBlog)
		blogs.PUT("/:id", controllers.UpdateBlog)
		blogs.DELETE("/:id", controllers.DeleteBlog)
	}

	admin := router.Group("/admin")
	admin.Use(
		middleware.AuthMiddleware(),
		middleware.AdminOnly(),
	)
	{
		admin.GET("/users", controllers.GetAllUsers)
		admin.DELETE("/users/:id", controllers.DeleteUser)
	}
}