package utils

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func HandleValidationError(err error) gin.H {
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		errors := make(map[string]string)
		for _, validationError := range validationErrors {
			root := strings.Split(validationError.Namespace(), ".")[0]
			rawPath := strings.TrimPrefix(validationError.Namespace(), root+".")
			parts := strings.Split(rawPath, ".")
			for i, part := range parts {
				if strings.Contains("part", "[") {
					idx := strings.Index(part, "[")
					base := part[:idx]
					index := part[idx:]
					parts[i] = base + index
				} else {
					parts[i] = camelToSnake(part)
				}
			}
			fieldPath := strings.Join(parts, ".")
			switch validationError.Tag() {
			case "gt":
				errors[fieldPath] = fieldPath + "must be greater than the specified value"
			case "lt":
				errors[fieldPath] = fieldPath + "must be less than the specified value"
			case "gte":
				errors[fieldPath] = fieldPath + "must be greater than or equal to the specified value"
			case "lte":
				errors[fieldPath] = fieldPath + "must be less than or equal to the specified value"
			case "slug":
				errors[fieldPath] = fieldPath + "must be a valid slug"
			case "uuid":
				errors[fieldPath] = fieldPath + "must be a valid UUID"
			case "min":
				errors[fieldPath] = fieldPath + "must be at least " + validationError.Param() + " characters long"
			case "max":
				errors[fieldPath] = fieldPath + "must be at most " + validationError.Param() + " characters long"
			case "min_int":
				errors[fieldPath] = fieldPath + "must be at least " + validationError.Param()
			case "max_int":
				errors[fieldPath] = fieldPath + "must be at most " + validationError.Param()
			case "oneof":
				allowedValues := strings.Join(strings.Split(validationError.Param(), " "), ", ")
				errors[fieldPath] = fieldPath + "must be one of the following values: " + allowedValues
			case "required":
				errors[fieldPath] = fieldPath + "is required"
			case "search":
				errors[fieldPath] = fieldPath + "must contain only alphanumeric characters and spaces"
			case "file_ext":
				allowedExtensions := strings.Split(validationError.Param(), ",")
				errors[fieldPath] = fieldPath + "must have one of the following file extensions: " + strings.Join(allowedExtensions, ", ")
			default:
				errors[fieldPath] = fieldPath + "is invalid"
			}
		}
		return gin.H{"errors": errors}
	}
	return gin.H{"error": "Invalid input" + err.Error()}
}

func RegisterValidators() error {
	v, ok := binding.Validator.Engine().(*validator.Validate)
	if !ok {
		return fmt.Errorf("failed to get validator engine")
	}

	var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	v.RegisterValidation("slug", func(fl validator.FieldLevel) bool {
		return slugRegex.MatchString(fl.Field().String())
	})

	var searchRegex = regexp.MustCompile(`^[a-zA-Z0-9\s]+$`)
	v.RegisterValidation("search", func(fl validator.FieldLevel) bool {
		return searchRegex.MatchString(fl.Field().String())
	})

	v.RegisterValidation("min_int", func(fl validator.FieldLevel) bool {
		minStr := fl.Param()
		minVal, err := strconv.ParseInt(minStr, 10, 64)
		if err != nil {
			return false
		}
		return fl.Field().Int() >= minVal
	})

	v.RegisterValidation("max_int", func(fl validator.FieldLevel) bool {
		maxStr := fl.Param()
		maxVal, err := strconv.ParseInt(maxStr, 10, 64)
		if err != nil {
			return false
		}
		return fl.Field().Int() <= maxVal
	})

	v.RegisterValidation("file_ext", func(fl validator.FieldLevel) bool {
		allowedExtensions := strings.Split(fl.Param(), ",")
		fileExt := strings.ToLower(filepath.Ext(fl.Field().String()))
		for _, ext := range allowedExtensions {
			if fileExt == "."+strings.TrimSpace(ext) {
				return true
			}
		}
		return false
	})

	return nil
}
