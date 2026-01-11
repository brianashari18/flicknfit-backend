package controllers

import (
	"flicknfit_backend/services"
	"flicknfit_backend/utils"
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// UploadController defines the HTTP handlers for file upload operations.
type UploadController interface {
	UploadImage(c *fiber.Ctx) error
}

type uploadController struct {
	storageService services.SupabaseStorageService
}

// NewUploadController creates and returns a new instance of UploadController.
func NewUploadController(storageService services.SupabaseStorageService) UploadController {
	return &uploadController{
		storageService: storageService,
	}
}

// UploadImage handles general image uploads.
// @Summary Upload an image
// @Description Upload an image to Supabase storage
// @Tags Upload
// @Accept multipart/form-data
// @Produce json
// @Param image formData file true "Image file to upload"
// @Param folder formData string false "Folder to upload to (default: general)"
// @Success 200 {object} utils.Response "Image uploaded successfully"
// @Failure 400 {object} utils.Response "Invalid file or request"
// @Failure 500 {object} utils.Response "Internal server error"
// @Router /upload/image [post]
func (ctrl *uploadController) UploadImage(c *fiber.Ctx) error {
	log.Println("UploadImage handler called")
	file, err := c.FormFile("image")
	if err != nil {
		return utils.SendError(c, http.StatusBadRequest, "Failed to get image from request: "+err.Error())
	}

	folder := c.FormValue("folder", "general")

	openedFile, err := file.Open()
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Failed to open image: "+err.Error())
	}
	defer openedFile.Close()

	filePath, err := ctrl.storageService.UploadImage(openedFile, file.Filename, folder)
	if err != nil {
		return utils.SendError(c, http.StatusInternalServerError, "Failed to upload image: "+err.Error())
	}

	// Generate a signed URL valid for 10 years (approx 315360000 seconds)
	// This is a workaround for private buckets to allow public access to the specific file
	signedURL, err := ctrl.storageService.GetSignedURL(filePath, 315360000)
	if err != nil {
		// Fallback to public URL if signing fails
		log.Printf("Failed to generate signed URL: %v", err)
		publicURL := ctrl.storageService.GetPublicURL(filePath)
		return utils.SendSuccess(c, "Image uploaded successfully (Public URL)", fiber.Map{
			"file_path": filePath,
			"url":       publicURL,
		})
	}

	return utils.SendSuccess(c, "Image uploaded successfully", fiber.Map{
		"file_path": filePath,
		"url":       signedURL,
	})
}
