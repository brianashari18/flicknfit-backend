package dtos

import (
	"flicknfit_backend/models"
)

// FAQResponseDTO represents the response DTO for FAQ data.
type FAQResponseDTO struct {
	ID       uint64 `json:"id"`
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Order    int    `json:"order"`
}

// ToFAQResponseDTO converts a FAQ model to FAQResponseDTO.
func ToFAQResponseDTO(faq *models.FAQ) FAQResponseDTO {
	return FAQResponseDTO{
		ID:       faq.ID,
		Question: faq.Question,
		Answer:   faq.Answer,
		Order:    faq.Order,
	}
}

// ToFAQResponseDTOs converts a slice of FAQ models to FAQResponseDTOs.
func ToFAQResponseDTOs(faqs []*models.FAQ) []FAQResponseDTO {
	result := make([]FAQResponseDTO, 0, len(faqs))
	for _, faq := range faqs {
		result = append(result, ToFAQResponseDTO(faq))
	}
	return result
}

// SupportTopicResponseDTO represents the response DTO for SupportTopic data.
type SupportTopicResponseDTO struct {
	ID      uint64 `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Icon    string `json:"icon"`
	Order   int    `json:"order"`
}

// ToSupportTopicResponseDTO converts a SupportTopic model to SupportTopicResponseDTO.
func ToSupportTopicResponseDTO(topic *models.SupportTopic) SupportTopicResponseDTO {
	return SupportTopicResponseDTO{
		ID:      topic.ID,
		Title:   topic.Title,
		Content: topic.Content,
		Icon:    topic.Icon,
		Order:   topic.Order,
	}
}

// ToSupportTopicResponseDTOs converts a slice of SupportTopic models to SupportTopicResponseDTOs.
func ToSupportTopicResponseDTOs(topics []*models.SupportTopic) []SupportTopicResponseDTO {
	result := make([]SupportTopicResponseDTO, 0, len(topics))
	for _, topic := range topics {
		result = append(result, ToSupportTopicResponseDTO(topic))
	}
	return result
}

// PrivacySectionResponseDTO represents the response DTO for PrivacySection data.
type PrivacySectionResponseDTO struct {
	ID      uint64 `json:"id"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Order   int    `json:"order"`
}

// ToPrivacySectionResponseDTO converts a PrivacySection model to PrivacySectionResponseDTO.
func ToPrivacySectionResponseDTO(section *models.PrivacySection) PrivacySectionResponseDTO {
	return PrivacySectionResponseDTO{
		ID:      section.ID,
		Title:   section.Title,
		Content: section.Content,
		Order:   section.Order,
	}
}

// ToPrivacySectionResponseDTOs converts a slice of PrivacySection models to PrivacySectionResponseDTOs.
func ToPrivacySectionResponseDTOs(sections []*models.PrivacySection) []PrivacySectionResponseDTO {
	result := make([]PrivacySectionResponseDTO, 0, len(sections))
	for _, section := range sections {
		result = append(result, ToPrivacySectionResponseDTO(section))
	}
	return result
}