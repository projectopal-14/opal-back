package main

import "time"

const (
	VaultStatusActive   = "active"
	VaultStatusDetached = "detached"
)

type Vault struct {
	ID             string        `gorm:"type:text;primaryKey"`
	Name           string        `gorm:"type:text;not null"`
	Path           string        `gorm:"type:text;not null;uniqueIndex"`
	Description    string        `gorm:"type:text"`
	IsActive       bool          `gorm:"not null;default:true"`
	Status         string        `gorm:"type:text;not null;default:'active'"`
	IndexingStatus string        `gorm:"type:text;not null;default:'pending'"`
	CreatedAt      time.Time     `gorm:"autoCreateTime"`
	UpdatedAt      time.Time     `gorm:"autoUpdateTime"`
	LastOpenedAt   *time.Time    `gorm:"type:datetime"`
	Settings       VaultSettings `gorm:"foreignKey:VaultID"`
}

type VaultSettings struct {
	ID                 string `gorm:"type:text;primaryKey"`
	VaultID            string `gorm:"type:text;not null;uniqueIndex"`
	DefaultNotesFolder string `gorm:"type:text"`
	AttachmentsFolder  string `gorm:"type:text"`
	ExcludedPaths      string `gorm:"type:text"`
	AIEnabled          bool   `gorm:"not null;default:false"`
	AIMode             string `gorm:"type:text"`
	SyncEnabled        bool   `gorm:"not null;default:false"`
	UseGitIgnore       bool   `gorm:"not null;default:false"`
}
