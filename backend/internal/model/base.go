package model

import (
	"time"
	"uuid"

	"iquartz/util.go"

	"gorm.io/gorm"
)

type BaseModel struct {
	ID        int            `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type BaseExternalID struct {
	ExternalID string `json:"external_id"`
}

func (m *BaseExternalID) BeforeCreate(tx *gorm.DB) error {
	if util.IsEmptyString(m.ExternalID) {
		m.ExternalID = uuid.New().String()
	}

	return nil
}

func (m *BaseExternalID) BeforeSave(tx *gorm.DB) error {
	if util.IsEmptyString(m.ExternalID) {
		m.ExternalID = uuid.New().String()
	}

	return nil
}
