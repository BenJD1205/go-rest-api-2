package v1handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) GetUsersV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "GetUsersV2 endpoint",
	})
}

func (h *UserHandler) GetUserByIdV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "GetUserByIdV2 endpoint",
	})
}

func (h *UserHandler) PostUserV2(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"message": "PostUserV2 endpoint",
	})
}

func (h *UserHandler) PutUserV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "PutUserV2 endpoint",
	})
}

func (h *UserHandler) DeleteUserV2(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "DeleteUserV2 endpoint",
	})
}
