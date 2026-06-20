package main

import (
	"errors"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

var ErrVaultNotFound = errors.New("vault not found")

type Database interface {
	RegisterVault(vault *Vault) (*Vault, error)
	ListVaults() ([]Vault, error)
	GetVaultByID(id string) (*Vault, error)
	ActivateVault(id string, openedAt time.Time) (*Vault, error)
	UpdateVault(id string, vaultUpdates VaultUpdateFields, settingsUpdates VaultSettingsUpdateFields) (*Vault, error)
	DetachVault(id string) (*Vault, error)
}

type VaultUpdateFields struct {
	Name           *string
	Description    *string
	Status         *string
	IndexingStatus *string
}

type VaultSettingsUpdateFields struct {
	DefaultNotesFolder *string
	AttachmentsFolder  *string
	ExcludedPaths      *string
	AIEnabled          *bool
	AIMode             *string
	SyncEnabled        *bool
	UseGitIgnore       *bool
}

type GormDatabase struct {
	db *gorm.DB
}

func initConnection(dsn string) (Database, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&Vault{}, &VaultSettings{}); err != nil {
		return nil, err
	}

	return &GormDatabase{db: db}, nil
}

func (d *GormDatabase) RegisterVault(vault *Vault) (*Vault, error) {
	err := d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Vault{}).Where("is_active = ?", true).Update("is_active", false).Error; err != nil {
			return err
		}

		if err := tx.Create(vault).Error; err != nil {
			return err
		}

		return tx.Preload("Settings").First(vault, "id = ?", vault.ID).Error
	})
	if err != nil {
		return nil, err
	}

	return vault, nil
}

func (d *GormDatabase) ListVaults() ([]Vault, error) {
	var vaults []Vault
	err := d.db.
		Preload("Settings").
		Where("status <> ?", VaultStatusDetached).
		Order("is_active DESC").
		Order("updated_at DESC").
		Order("name ASC").
		Find(&vaults).
		Error
	if err != nil {
		return nil, err
	}

	return vaults, nil
}

func (d *GormDatabase) GetVaultByID(id string) (*Vault, error) {
	var vault Vault
	if err := d.db.Preload("Settings").First(&vault, "id = ?", id).Error; err != nil {
		return nil, convertRecordNotFound(err)
	}

	return &vault, nil
}

func (d *GormDatabase) ActivateVault(id string, openedAt time.Time) (*Vault, error) {
	var vault Vault
	err := d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Vault{}).Where("is_active = ?", true).Update("is_active", false).Error; err != nil {
			return err
		}

		result := tx.Model(&Vault{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"is_active":      true,
				"last_opened_at": &openedAt,
				"status":         VaultStatusActive,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrVaultNotFound
		}

		return tx.Preload("Settings").First(&vault, "id = ?", id).Error
	})
	if err != nil {
		return nil, convertRecordNotFound(err)
	}

	return &vault, nil
}

func (d *GormDatabase) UpdateVault(id string, vaultUpdates VaultUpdateFields, settingsUpdates VaultSettingsUpdateFields) (*Vault, error) {
	var vault Vault
	err := d.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&Vault{}, "id = ?", id).Error; err != nil {
			return err
		}

		if err := tx.Model(&Vault{}).Where("id = ?", id).Updates(vaultUpdates).Error; err != nil {
			return err
		}

		if err := upsertVaultSettings(tx, id, settingsUpdates); err != nil {
			return err
		}

		return tx.Preload("Settings").First(&vault, "id = ?", id).Error
	})
	if err != nil {
		return nil, convertRecordNotFound(err)
	}

	return &vault, nil
}

func (d *GormDatabase) DetachVault(id string) (*Vault, error) {
	var vault Vault
	err := d.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&Vault{}).
			Where("id = ?", id).
			Updates(map[string]any{
				"is_active": false,
				"status":    VaultStatusDetached,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrVaultNotFound
		}

		return tx.Preload("Settings").First(&vault, "id = ?", id).Error
	})
	if err != nil {
		return nil, convertRecordNotFound(err)
	}

	return &vault, nil
}

func upsertVaultSettings(tx *gorm.DB, vaultID string, updates VaultSettingsUpdateFields) error {
	var settings VaultSettings
	err := tx.Where("vault_id = ?", vaultID).First(&settings).Error
	if err != nil {
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		settings = newVaultSettings(vaultID, updates)
		return tx.Create(&settings).Error
	}

	return tx.Model(&settings).Updates(updates).Error
}

func newVaultSettings(vaultID string, u VaultSettingsUpdateFields) VaultSettings {
	s := VaultSettings{ID: uuid.NewString(), VaultID: vaultID}
	if u.DefaultNotesFolder != nil {
		s.DefaultNotesFolder = *u.DefaultNotesFolder
	}
	if u.AttachmentsFolder != nil {
		s.AttachmentsFolder = *u.AttachmentsFolder
	}
	if u.ExcludedPaths != nil {
		s.ExcludedPaths = *u.ExcludedPaths
	}
	if u.AIEnabled != nil {
		s.AIEnabled = *u.AIEnabled
	}
	if u.AIMode != nil {
		s.AIMode = *u.AIMode
	}
	if u.SyncEnabled != nil {
		s.SyncEnabled = *u.SyncEnabled
	}
	if u.UseGitIgnore != nil {
		s.UseGitIgnore = *u.UseGitIgnore
	}
	return s
}
func convertRecordNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrVaultNotFound
	}
	return err
}
