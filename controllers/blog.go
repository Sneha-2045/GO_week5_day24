package controllers

import (
	"net/http"

	"blog-api/config"
	"blog-api/models"

	"github.com/gin-gonic/gin"
)

func CreateBlog(c *gin.Context) {

	var blog models.Blog

	if err := c.ShouldBindJSON(&blog); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	userID := c.MustGet("userID").(uint)

	blog.UserID = userID

	config.DB.Create(&blog)

	c.JSON(http.StatusCreated, blog)
}

func GetBlogs(c *gin.Context) {

	var blogs []models.Blog

	config.DB.Find(&blogs)

	c.JSON(http.StatusOK, blogs)
}

func GetBlog(c *gin.Context) {

	id := c.Param("id")

	var blog models.Blog

	if err := config.DB.First(&blog, id).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	c.JSON(http.StatusOK, blog)
}

func UpdateBlog(c *gin.Context) {

	id := c.Param("id")

	var blog models.Blog

	if err := config.DB.First(&blog, id).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	userID := c.MustGet("userID").(uint)
	role := c.MustGet("role").(string)

	if blog.UserID != userID && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not allowed to update this blog",
		})
		return
	}

	var input models.Blog

	if err := c.ShouldBindJSON(&input); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	blog.Title = input.Title
	blog.Content = input.Content

	config.DB.Save(&blog)

	c.JSON(http.StatusOK, blog)
}

func DeleteBlog(c *gin.Context) {

	id := c.Param("id")

	var blog models.Blog

	if err := config.DB.First(&blog, id).Error; err != nil {

		c.JSON(http.StatusNotFound, gin.H{
			"error": "Blog not found",
		})
		return
	}

	userID := c.MustGet("userID").(uint)
	role := c.MustGet("role").(string)

	if blog.UserID != userID && role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "You are not allowed to delete this blog",
		})
		return
	}

	config.DB.Delete(&blog)

	c.JSON(http.StatusOK, gin.H{
		"message": "Blog deleted successfully",
	})
}