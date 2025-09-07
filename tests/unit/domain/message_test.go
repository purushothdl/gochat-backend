package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/purushothdl/gochat-backend/internal/domain/message"
	"github.com/stretchr/testify/assert"
)

func TestMessageDomain_NewTextMessage(t *testing.T) {
	roomID := uuid.New().String()
	userID := uuid.New().String()
	content := "Hello, world!"

	msg := message.NewTextMessage(roomID, userID, content)

	assert.NotEmpty(t, msg.ID)
	assert.Equal(t, roomID, msg.RoomID)
	assert.Equal(t, userID, *msg.UserID)
	assert.Equal(t, content, msg.Content)
	assert.Equal(t, message.TypeText, msg.Type)
	assert.NotEmpty(t, msg.CreatedAt)
	assert.True(t, msg.UpdatedAt.IsZero())
	assert.Nil(t, msg.DeletedAt)
}

func TestMessageDomain_MessageType(t *testing.T) {
	assert.Equal(t, "TEXT", string(message.TypeText))
	assert.Equal(t, "SYSTEM", string(message.TypeSystem))
}

func TestMessageDomain_Structure(t *testing.T) {
	roomID := uuid.New().String()
	userID := uuid.New().String()
	content := "Test message"

	msg := message.NewTextMessage(roomID, userID, content)

	assert.IsType(t, "", msg.ID)
	assert.IsType(t, "", msg.RoomID)
	assert.IsType(t, (*string)(nil), msg.UserID)
	assert.IsType(t, "", msg.Content)
	assert.IsType(t, message.TypeText, msg.Type)
	assert.IsType(t, time.Time{}, msg.CreatedAt)
	assert.IsType(t, time.Time{}, msg.UpdatedAt)
	assert.IsType(t, (*time.Time)(nil), msg.DeletedAt)
}

func TestMessageDomain_PointerUserID(t *testing.T) {
	roomID := uuid.New().String()
	userID := uuid.New().String()
	content := "Test message"

	msg := message.NewTextMessage(roomID, userID, content)

	assert.NotNil(t, msg.UserID)
	assert.Equal(t, userID, *msg.UserID)
}

func TestMessageDomain_ImmutableFields(t *testing.T) {
	roomID := uuid.New().String()
	userID := uuid.New().String()
	content := "Test message"

	msg := message.NewTextMessage(roomID, userID, content)

	originalID := msg.ID
	originalCreatedAt := msg.CreatedAt

	assert.NotEmpty(t, originalID)
	assert.NotEmpty(t, originalCreatedAt)

	// Ensure ID and CreatedAt are not zero values
	assert.NotEqual(t, uuid.Nil.String(), originalID)
	assert.False(t, originalCreatedAt.IsZero())
}