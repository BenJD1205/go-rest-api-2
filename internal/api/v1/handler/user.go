package v1handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct{}

type GetUsersByIdV1Param struct {
	ID int `uri:"id" binding:"gt=0"`
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) GetUsersV1(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	if id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "GetUsersV1 endpoint",
		"user_id": id,
	})
}

func (h *UserHandler) GetUserByIdV1(c *gin.Context) {
	var param GetUsersByIdV1Param
	if err := c.ShouldBindUri(&param); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "GetUserByIdV1 endpoint",
		"user_id": param.ID,
	})
}

func (h *UserHandler) PostUserV1(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{
		"message": "PostUserV1 endpoint",
	})
}

func (h *UserHandler) PutUserV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "PutUserV1 endpoint",
	})
}

func (h *UserHandler) DeleteUserV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "DeleteUserV1 endpoint",
	})
}
