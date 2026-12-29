package v1handler

import (
	"go-rest-api-2/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct{}

type GetCategoriesByCategoryV1Request struct {
	Category string `uri:"category" binding:"oneof=php python golang java csharp ruby"`
}

type PostCategoryV1Params struct {
	Name   string `form:"name" binding:"required,min=3,max=100"`
	Status string `form:"status" binding:"omitempty,oneof=1 2"`
}

var validCategory = map[string]bool{
	"php":    true,
	"python": true,
	"golang": true,
	"java":   true,
	"csharp": true,
	"ruby":   true,
}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{}
}

func (h *CategoryHandler) GetCategoriesByCategoryV1(c *gin.Context) {
	var params GetCategoriesByCategoryV1Request
	if err := c.ShouldBindUri(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.HandleValidationError(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "GetCategoriesByCategoryV1 endpoint",
	})
}

func (h *CategoryHandler) PostCategoryV1(c *gin.Context) {
	var params PostCategoryV1Params
	if err := c.ShouldBind(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.HandleValidationError(err))
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "PostCategoryV1 endpoint",
	})
}
