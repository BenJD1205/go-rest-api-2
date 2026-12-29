package v1handler

import (
	"go-rest-api-2/utils"
	"net/http"
	"regexp"
	"uuid"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct{}

type GetProductsV1Params struct {
	Search string `form:"search" binding:"required,min=3,max=50,search*"`
	Limit  int    `form:"limit" binding:"omitempty,gte=1,lte=100"`
}

type ProductImage struct {
	ImageName string `json:"image_name" binding:"required"`
	ImageLink string `json:"image_link" binding:"required,file_ext=jpg jpeg png"`
}

type ProductAttribute struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value" binding:"required"`
}

type ProductInfo struct {
	InfoKey   string `json:"info_key" binding:"required"`
	InfoValue string `json:"info_value" binding:"required"`
}

type PostProductV1Params struct {
	Name              string                 `json:"name" binding:"required,min=3,max=100"`
	Price             float64                `json:"price" binding:"required,gt=0"`
	Display           bool                   `json:"display" binding:"omitempty"`
	ProductImages     []ProductImage         `json:"product_images" binding:"omitempty,dive"`
	Tags              []string               `json:"tags" binding:"omitempty,dive,required,min=1,max=30"`
	ProductAttributes []ProductAttribute     `json:"product_attributes" binding:"required,gt=0,dive"`
	ProductInfo       map[string]ProductInfo `json:"product_info" binding:"required,gt=0,dive"`
	ProductMetadata   map[string]any         `json:"product_metadata" binding:"omitempty"`
}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
var searchRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

func (h *ProductHandler) GetProductsV1(c *gin.Context) {
	// search := c.Query("search")
	// if search != "" {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Search is required"})
	// 	return
	// }

	// if len(search) < 3 || len(search) > 50 {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Search query must be between 3 and 50 characters long"})
	// 	return
	// }

	// if !searchRegex.MatchString(search) {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Search query contains invalid characters"})
	// 	return
	// }

	// limitStr := c.DefaultQuery("limit", "10")
	// limit, err := strconv.Atoi(limitStr)
	// if err != nil || limit <= 0 {
	// 	c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
	// 	return
	// }

	var params GetProductsV1Params
	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.HandleValidationError(err))
		return
	}

	if params.Limit == 0 {
		params.Limit = 10 // Default limit
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "GetProductsV1 endpoint",
	})
}

func (h *ProductHandler) GetProductByIdV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "GetProductByIdV1 endpoint",
	})
}

func (h *ProductHandler) GetProductBySlugV1(c *gin.Context) {
	slug := c.Param("slug")
	if !slugRegex.MatchString(slug) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product slug"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "GetProductBySlugV1 endpoint",
	})
}

func (h *ProductHandler) PostProductV1(c *gin.Context) {

	params := PostProductV1Params{Display: true}
	if err := c.ShouldBindJSON(&params); err != nil {
		c.JSON(http.StatusBadRequest, utils.HandleValidationError(err))
		return
	}

	for key := range params.ProductInfo {
		if _, key := uuid.Parse(key); key != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid UUID in product_info key"})
			return
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "PostProductV1 endpoint",
		"data":    params,
	})
}

func (h *ProductHandler) PutProductV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "PutProductV1 endpoint",
	})
}

func (h *ProductHandler) DeleteProductV1(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "DeleteUserV1 endpoint",
	})
}
