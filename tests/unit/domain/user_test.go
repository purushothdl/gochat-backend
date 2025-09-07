package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/purushothdl/gochat-backend/internal/domain/user"
	"github.com/stretchr/testify/assert"
)

func TestUserDomain_NewDefaultUserSettings(t *testing.T) {
	settings := user.NewDefaultUserSettings()

	assert.Equal(t, "light", settings.Theme)
	assert.True(t, settings.NotificationsEnabled)
	assert.Equal(t, "en", settings.Language)
}

func TestUserDomain_UserStructure(t *testing.T) {
	userID := uuid.New().String()
	email := "test@example.com"
	name := "John Doe"
	imageURL := "https://example.com/avatar.jpg"
	passwordHash := "hashedpassword"

	u := &user.User{
		ID:           userID,
		Email:        email,
		Name:         name,
		ImageURL:     imageURL,
		PasswordHash: passwordHash,
		Settings:     user.NewDefaultUserSettings(),
		CreatedAt:    time.Now(),
		IsVerified:   false,
	}

	assert.Equal(t, userID, u.ID)
	assert.Equal(t, email, u.Email)
	assert.Equal(t, name, u.Name)
	assert.Equal(t, imageURL, u.ImageURL)
	assert.Equal(t, passwordHash, u.PasswordHash)
	assert.Equal(t, "light", u.Settings.Theme)
	assert.True(t, u.Settings.NotificationsEnabled)
	assert.Equal(t, "en", u.Settings.Language)
	assert.False(t, u.IsVerified)
	assert.Nil(t, u.LastLogin)
	assert.Nil(t, u.DeletedAt)
}

func TestUserDomain_SettingsStructure(t *testing.T) {
	settings := user.UserSettings{
		Theme:                "dark",
		NotificationsEnabled: false,
		Language:             "es",
	}

	assert.Equal(t, "dark", settings.Theme)
	assert.False(t, settings.NotificationsEnabled)
	assert.Equal(t, "es", settings.Language)
}

func TestUserDomain_ToSharedType(t *testing.T) {
	userID := uuid.New().String()
	email := "test@example.com"
	name := "John Doe"
	imageURL := "https://example.com/avatar.jpg"
	now := time.Now()

	u := &user.User{
		ID:         userID,
		Email:      email,
		Name:       name,
		ImageURL:   imageURL,
		CreatedAt:  now,
		UpdatedAt:  now,
		IsVerified: true,
		LastLogin:  &now,
	}

	sharedUser := u.ToSharedType()

	assert.Equal(t, userID, sharedUser.ID)
	assert.Equal(t, email, sharedUser.Email)
	assert.Equal(t, name, sharedUser.Name)
	assert.Equal(t, imageURL, sharedUser.ImageURL)
	assert.Equal(t, now, sharedUser.CreatedAt)
	assert.Equal(t, now, sharedUser.UpdatedAt)
	assert.True(t, sharedUser.IsVerified)
	assert.Equal(t, now, *sharedUser.LastLogin)
}

func TestUserDomain_Timestamps(t *testing.T) {
	userID := uuid.New().String()
	email := "test@example.com"
	name := "John Doe"
	now := time.Now()

	u := &user.User{
		ID:        userID,
		Email:     email,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}

	assert.Equal(t, now, u.CreatedAt)
	assert.Equal(t, now, u.UpdatedAt)
}

func TestUserDomain_OptionalFields(t *testing.T) {
	userID := uuid.New().String()
	email := "test@example.com"
	name := "John Doe"
	loginTime := time.Now()

	u := &user.User{
		ID:        userID,
		Email:     email,
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		LastLogin: &loginTime,
	}

	assert.NotNil(t, u.LastLogin)
	assert.Equal(t, loginTime, *u.LastLogin)

	// Test with nil LastLogin
	u.LastLogin = nil
	assert.Nil(t, u.LastLogin)
}