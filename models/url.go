package models

import (
	"time"

	"gorm.io/gorm"
)

type Url struct {
	ID           uint   `gorm:"primaryKey"`
	OriginalUrl  string `gorm:"not null"`
	ShortenedUrl string `gorm:"uniqueIndex;not null"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}
