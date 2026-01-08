package handlers

import (
	"amirbakhtiari/haft-gallery/internal/core/ports"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ImageHandler struct {
	service ports.ImageService
}

func NewImageHandler(s ports.ImageService) *ImageHandler {
	return &ImageHandler{service: s}
}

func (h *ImageHandler) UploadHandle(c *gin.Context) {
	name := c.PostForm("name")
	code := c.PostForm("code")

	if name == "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "نام و کد الزامی هستند"})
		return
	}

	processFile := func(fieldName string) (string, error) {
		file, err := c.FormFile(fieldName)
		if err != nil {
			return "", err
		}

		ext := filepath.Ext(file.Filename)
		newFileName := uuid.New().String() + ext
		filePath := "uploads/" + newFileName

		if err := c.SaveUploadedFile(file, filePath); err != nil {
			return "", err
		}
		return filePath, nil
	}

	frontPath, errF := processFile("front")
	sidePath, errS := processFile("side")
	backPath, errB := processFile("back")

	if errF != nil || errS != nil || errB != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ارسال هر سه تصویر الزامی است"})
		return
	}

	err := h.service.CreateImageSet(name, code, frontPath, sidePath, backPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در ذخیره داده‌ها"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "مجموعه تصاویر با موفقیت ایجاد شد"})
}

func (h *ImageHandler) ListHandle(c *gin.Context) {
	search := c.Query("search")
	sort := c.Query("sort") // newest or oldest

	images, err := h.service.ListImages(search, sort)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "خطا در دریافت لیست"})
		return
	}

	var response []ImageResponse
	for _, img := range images {
		response = append(response, ImageResponse{
			ID:        img.ID,
			Code:      img.Code,
			Name:      img.Name,
			FrontURL:  img.FrontURL,
			SideURL:   img.SideURL,
			BackURL:   img.BackURL,
			CreatedAt: img.CreatedAt.Format("2006-01-02 15:04:05"),
		})
	}

	c.JSON(http.StatusOK, response)
}
