package controllers

import (
	"net/http"

	"blog-api/config"
	"blog-api/models"

	"github.com/gin-gonic/gin"
)

func GetAllUsers(c *gin.Context) {

	var users []models.User

	config.DB.Find(&users)

	c.JSON(http.StatusOK, users)
}

func DeleteUser(c *gin.Context) {

	id := c.Param("id")

	if err := config.DB.Delete(&models.User{}, id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Unable to delete user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
	})
}