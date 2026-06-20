package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
)

const appName = "ProjectOpal"

type CreateVaultInput struct {
	Name        string
	Description string
	Path        string
}

type ConnectVaultInput struct {
	Name        string
	Description string
	Path        string
}

type UpdateVaultInput struct {
	ID             string
	Name           *string
	Description    *string
	Status         *string
	IndexingStatus *string
	Settings       *UpdateVaultSettingsInput
}

type UpdateVaultSettingsInput struct {
	DefaultNotesFolder *string
	AttachmentsFolder  *string
	ExcludedPaths      *string
	AIEnabled          *bool
	AIMode             *string
	SyncEnabled        *bool
	UseGitIgnore       *bool
}

func CreateVault(db Database, input CreateVaultInput) (*Vault, error) {
	vaultPath := filepath.Join(input.Path, input.Name)
	if err := ensureDirectory(vaultPath); err != nil {
		return nil, err
	}

	vaultName := strings.TrimSpace(input.Name)
	if vaultName == "" {
		vaultName = filepath.Base(vaultPath)
	}

	return registerVault(db, vaultName, strings.TrimSpace(input.Description), vaultPath)
}

func ConnectExistingVault(db Database, input ConnectVaultInput) (*Vault, error) {
	vaultPath, err := filepath.Abs(strings.TrimSpace(input.Path))
	if err != nil {
		return nil, fmt.Errorf("resolve vault path: %w", err)
	}

	if err := ensureExistingDirectory(vaultPath); err != nil {
		return nil, err
	}
	if err := checkDirectoryReadWrite(vaultPath); err != nil {
		return nil, err
	}

	vaultName := strings.TrimSpace(input.Name)
	if vaultName == "" {
		vaultName = filepath.Base(vaultPath)
	}

	return registerVault(db, vaultName, strings.TrimSpace(input.Description), vaultPath)
}

func ListVaults(db Database) ([]Vault, error) {
	return db.ListVaults()
}

func OpenVault(db Database, vaultID string) (*Vault, error) {
	vaultID = strings.TrimSpace(vaultID)
	if vaultID == "" {
		return nil, errors.New("vault id is required")
	}

	vault, err := db.GetVaultByID(vaultID)
	if err != nil {
		if errors.Is(err, ErrVaultNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrVaultNotFound, vaultID)
		}
		return nil, err
	}
	if vault.Status == VaultStatusDetached {
		return nil, fmt.Errorf("vault is detached: %s", vaultID)
	}

	if err := ensureExistingDirectory(vault.Path); err != nil {
		return nil, err
	}
	if err := checkDirectoryReadWrite(vault.Path); err != nil {
		return nil, err
	}

	now := time.Now()
	vault, err = db.ActivateVault(vault.ID, now)
	if err != nil {
		if errors.Is(err, ErrVaultNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrVaultNotFound, vaultID)
		}
		return nil, err
	}

	return vault, nil
}

func UpdateVault(db Database, input UpdateVaultInput) (*Vault, error) {
	vaultID := strings.TrimSpace(input.ID)
	if vaultID == "" {
		return nil, errors.New("vault id is required")
	}

	vaultUpdates, err := buildVaultUpdates(input)
	if err != nil {
		return nil, err
	}
	settingsUpdates := VaultSettingsUpdateFields{}
	if input.Settings != nil {
		settingsUpdates = buildVaultSettingsUpdates(*input.Settings)
	}

	vault, err := db.UpdateVault(vaultID, vaultUpdates, settingsUpdates)
	if err != nil {
		if errors.Is(err, ErrVaultNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrVaultNotFound, vaultID)
		}
		return nil, err
	}

	return vault, nil
}

func DetachVault(db Database, vaultID string) (*Vault, error) {
	vaultID = strings.TrimSpace(vaultID)
	if vaultID == "" {
		return nil, errors.New("vault id is required")
	}

	vault, err := db.DetachVault(vaultID)
	if err != nil {
		if errors.Is(err, ErrVaultNotFound) {
			return nil, fmt.Errorf("%w: %s", ErrVaultNotFound, vaultID)
		}
		return nil, err
	}

	return vault, nil
}

func registerVault(db Database, name, description, vaultPath string) (*Vault, error) {
	now := time.Now()
	vaultID := uuid.NewString()
	vault := &Vault{
		ID:             vaultID,
		Name:           name,
		Path:           vaultPath,
		Description:    description,
		IsActive:       true,
		Status:         VaultStatusActive,
		IndexingStatus: "pending",
		LastOpenedAt:   &now,
		Settings: VaultSettings{
			ID:      uuid.NewString(),
			VaultID: vaultID,
		},
	}

	return db.RegisterVault(vault)
}

func buildVaultUpdates(input UpdateVaultInput) (VaultUpdateFields, error) {
	updates := VaultUpdateFields{}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return VaultUpdateFields{}, errors.New("vault name cannot be empty")
		}
		updates.Name = &name
	}
	if input.Description != nil {
		description := strings.TrimSpace(*input.Description)
		updates.Description = &description
	}
	if input.Status != nil {
		status := strings.TrimSpace(*input.Status)
		if status == "" {
			return VaultUpdateFields{}, errors.New("vault status cannot be empty")
		}
		updates.Status = &status
	}
	if input.IndexingStatus != nil {
		indexingStatus := strings.TrimSpace(*input.IndexingStatus)
		if indexingStatus == "" {
			return VaultUpdateFields{}, errors.New("vault indexing status cannot be empty")
		}
		updates.IndexingStatus = &indexingStatus
	}
	return updates, nil
}

func buildVaultSettingsUpdates(input UpdateVaultSettingsInput) VaultSettingsUpdateFields {
	updates := VaultSettingsUpdateFields{}
	if input.DefaultNotesFolder != nil {
		defaultNotesFolder := strings.TrimSpace(*input.DefaultNotesFolder)
		updates.DefaultNotesFolder = &defaultNotesFolder
	}
	if input.AttachmentsFolder != nil {
		attachmentsFolder := strings.TrimSpace(*input.AttachmentsFolder)
		updates.AttachmentsFolder = &attachmentsFolder
	}
	if input.ExcludedPaths != nil {
		excludedPaths := strings.TrimSpace(*input.ExcludedPaths)
		updates.ExcludedPaths = &excludedPaths
	}
	if input.AIEnabled != nil {
		updates.AIEnabled = input.AIEnabled
	}
	if input.AIMode != nil {
		aiMode := strings.TrimSpace(*input.AIMode)
		updates.AIMode = &aiMode
	}
	if input.SyncEnabled != nil {
		updates.SyncEnabled = input.SyncEnabled
	}
	if input.UseGitIgnore != nil {
		updates.UseGitIgnore = input.UseGitIgnore
	}
	return updates
}

func ensureExistingDirectory(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("vault directory does not exist: %s", path)
		}
		return fmt.Errorf("check vault path: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("vault path is not a directory: %s", path)
	}
	return nil
}

func checkDirectoryReadWrite(path string) error {
	if _, err := os.ReadDir(path); err != nil {
		return fmt.Errorf("directory not readable: %w", err)
	}

	file, err := os.CreateTemp(path, ".write-check-*")
	if err != nil {
		return fmt.Errorf("directory not writable: %w", err)
	}

	tempPath := file.Name()

	defer os.Remove(tempPath)

	if err := file.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}

	return nil
}

func ensureDirectory(path string) error {
	info, err := os.Stat(path)
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("vault path exists and is not a directory: %s", path)
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check vault path: %w", err)
	}
	if err := os.MkdirAll(path, 0755); err != nil {
		return fmt.Errorf("create vault directory: %w", err)
	}
	return nil
}
