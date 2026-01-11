package repositories

import (
	"flicknfit_backend/models"

	"gorm.io/gorm"
)

// ContentRepository defines the interface for data access operations on content models.
//
//go:generate mockery --name ContentRepository
type ContentRepository interface {
	GetAllActiveFAQs() ([]*models.FAQ, error)
	GetAllActiveSupportTopics() ([]*models.SupportTopic, error)
	GetAllActivePrivacySections() ([]*models.PrivacySection, error)
}

// contentRepository is the implementation of ContentRepository.
type contentRepository struct {
	BaseRepository
}

// NewContentRepository creates and returns a new instance of ContentRepository.
func NewContentRepository(db *gorm.DB) ContentRepository {
	return &contentRepository{BaseRepository{DB: db}}
}

// GetAllActiveFAQs retrieves all active FAQ records ordered by order field.
func (r *contentRepository) GetAllActiveFAQs() ([]*models.FAQ, error) {
	var faqs []*models.FAQ
	if err := r.DB.Where("is_active = ?", true).Order("`order` ASC").Find(&faqs).Error; err != nil {
		return nil, err
	}
	return faqs, nil
}

// GetAllActiveSupportTopics retrieves all active support topic records ordered by order field.
func (r *contentRepository) GetAllActiveSupportTopics() ([]*models.SupportTopic, error) {
	var topics []*models.SupportTopic
	if err := r.DB.Where("is_active = ?", true).Order("`order` ASC").Find(&topics).Error; err != nil {
		return nil, err
	}
	return topics, nil
}

// GetAllActivePrivacySections retrieves all active privacy section records ordered by order field.
func (r *contentRepository) GetAllActivePrivacySections() ([]*models.PrivacySection, error) {
	var sections []*models.PrivacySection
	if err := r.DB.Where("is_active = ?", true).Order("`order` ASC").Find(&sections).Error; err != nil {
		return nil, err
	}
	return sections, nil
}