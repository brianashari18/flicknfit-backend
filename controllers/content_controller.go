package controllers

import (
	"flicknfit_backend/services"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// ContentController defines the HTTP handlers for content-related operations using Fiber.
type ContentController interface {
	GetFAQs(c *fiber.Ctx) error
	GetSupportTopics(c *fiber.Ctx) error
	GetPrivacySections(c *fiber.Ctx) error
}

// contentController is the implementation of ContentController.
type contentController struct {
	service services.ContentService
}

// NewContentController creates and returns a new instance of ContentController.
func NewContentController(service services.ContentService) ContentController {
	return &contentController{service: service}
}

// GetFAQs retrieves all active FAQs.
// @Summary Get all FAQs
// @Description Retrieve a list of all active frequently asked questions
// @Tags Content
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]dtos.FAQResponseDTO} "FAQs retrieved successfully"
// @Failure 500 {object} utils.Response "Internal server error"
// @Router /content/faqs [get]
func (ctrl *contentController) GetFAQs(c *fiber.Ctx) error {
	faqs, err := ctrl.service.GetAllFAQs()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
			"data":    nil,
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "FAQs retrieved successfully",
		"data":    faqs,
	})
}

// GetSupportTopics retrieves all active support topics.
// @Summary Get all support topics
// @Description Retrieve a list of all active support topics
// @Tags Content
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]dtos.SupportTopicResponseDTO} "Support topics retrieved successfully"
// @Failure 500 {object} utils.Response "Internal server error"
// @Router /content/support-topics [get]
func (ctrl *contentController) GetSupportTopics(c *fiber.Ctx) error {
	topics, err := ctrl.service.GetAllSupportTopics()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
			"data":    nil,
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Support topics retrieved successfully",
		"data":    topics,
	})
}

// GetPrivacySections retrieves all active privacy policy sections.
// @Summary Get all privacy policy sections
// @Description Retrieve a list of all active privacy policy sections
// @Tags Content
// @Accept json
// @Produce json
// @Success 200 {object} utils.Response{data=[]dtos.PrivacySectionResponseDTO} "Privacy sections retrieved successfully"
// @Failure 500 {object} utils.Response "Internal server error"
// @Router /content/privacy-sections [get]
func (ctrl *contentController) GetPrivacySections(c *fiber.Ctx) error {
	sections, err := ctrl.service.GetAllPrivacySections()
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": err.Error(),
			"data":    nil,
		})
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{
		"status":  "success",
		"message": "Privacy sections retrieved successfully",
		"data":    sections,
	})
}