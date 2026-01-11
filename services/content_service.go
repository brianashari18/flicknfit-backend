package services

import (
	"errors"
	"flicknfit_backend/dtos"
	"flicknfit_backend/repositories"
)

// ContentService defines the interface for business logic related to content.
type ContentService interface {
	GetAllFAQs() ([]dtos.FAQResponseDTO, error)
	GetAllSupportTopics() ([]dtos.SupportTopicResponseDTO, error)
	GetAllPrivacySections() ([]dtos.PrivacySectionResponseDTO, error)
}

// contentService is the implementation of ContentService.
type contentService struct {
	contentRepository repositories.ContentRepository
}

// NewContentService creates a new instance of ContentService.
func NewContentService(contentRepository repositories.ContentRepository) ContentService {
	return &contentService{
		contentRepository: contentRepository,
	}
}

// GetAllFAQs retrieves all active FAQs and transforms them to DTOs.
func (s *contentService) GetAllFAQs() ([]dtos.FAQResponseDTO, error) {
	faqs, err := s.contentRepository.GetAllActiveFAQs()
	if err != nil {
		return nil, errors.New("failed to retrieve FAQs")
	}
	
	response := dtos.ToFAQResponseDTOs(faqs)
	return response, nil
}

// GetAllSupportTopics retrieves all active support topics and transforms them to DTOs.
func (s *contentService) GetAllSupportTopics() ([]dtos.SupportTopicResponseDTO, error) {
	topics, err := s.contentRepository.GetAllActiveSupportTopics()
	if err != nil {
		return nil, errors.New("failed to retrieve support topics")
	}
	
	response := dtos.ToSupportTopicResponseDTOs(topics)
	return response, nil
}

// GetAllPrivacySections retrieves all active privacy sections and transforms them to DTOs.
func (s *contentService) GetAllPrivacySections() ([]dtos.PrivacySectionResponseDTO, error) {
	sections, err := s.contentRepository.GetAllActivePrivacySections()
	if err != nil {
		return nil, errors.New("failed to retrieve privacy sections")
	}
	
	response := dtos.ToPrivacySectionResponseDTOs(sections)
	return response, nil
}