package domain

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/purushothdl/gochat-backend/internal/domain/room"
	"github.com/stretchr/testify/assert"
)

func TestRoomDomain_NewPrivateRoom(t *testing.T) {
	name := "Private Room"

	r := room.NewPrivateRoom(name)

	assert.NotEmpty(t, r.ID)
	assert.Equal(t, name, r.Name)
	assert.Equal(t, room.PrivateRoom, r.Type)
	assert.False(t, r.IsBroadcastOnly)
	assert.NotEmpty(t, r.CreatedAt)
	assert.True(t, r.UpdatedAt.IsZero())
	assert.Nil(t, r.DeletedAt)
}

func TestRoomDomain_RoomType(t *testing.T) {
	assert.Equal(t, "DIRECT", string(room.DirectRoom))
	assert.Equal(t, "PRIVATE", string(room.PrivateRoom))
	assert.Equal(t, "PUBLIC", string(room.PublicRoom))
}

func TestRoomDomain_MemberRole(t *testing.T) {
	assert.Equal(t, "ADMIN", string(room.AdminRole))
	assert.Equal(t, "MEMBER", string(room.RegularRole))
}

func TestRoomDomain_Structure(t *testing.T) {
	name := "Test Room"

	r := room.NewPrivateRoom(name)

	assert.IsType(t, "", r.ID)
	assert.IsType(t, "", r.Name)
	assert.IsType(t, room.PrivateRoom, r.Type)
	assert.IsType(t, false, r.IsBroadcastOnly)
	assert.IsType(t, time.Time{}, r.CreatedAt)
	assert.IsType(t, time.Time{}, r.UpdatedAt)
	assert.IsType(t, (*time.Time)(nil), r.DeletedAt)
}

func TestRoomDomain_RoomMembership(t *testing.T) {
	roomID := uuid.New().String()
	userID := uuid.New().String()

	membership := &room.RoomMembership{
		RoomID: roomID,
		UserID: userID,
		Role:   room.RegularRole,
	}

	assert.Equal(t, roomID, membership.RoomID)
	assert.Equal(t, userID, membership.UserID)
	assert.Equal(t, room.RegularRole, membership.Role)
	assert.NotEmpty(t, membership.CreatedAt)
	assert.True(t, membership.UpdatedAt.IsZero())
}

func TestRoomDomain_ImmutableFields(t *testing.T) {
	name := "Test Room"

	r := room.NewPrivateRoom(name)

	originalID := r.ID
	originalCreatedAt := r.CreatedAt

	assert.NotEmpty(t, originalID)
	assert.NotEmpty(t, originalCreatedAt)

	// Ensure ID and CreatedAt are not zero values
	assert.NotEqual(t, uuid.Nil.String(), originalID)
	assert.False(t, originalCreatedAt.IsZero())
}

func TestRoomDomain_DefaultValues(t *testing.T) {
	name := "Test Room"

	r := room.NewPrivateRoom(name)

	// Default values should be set correctly
	assert.False(t, r.IsBroadcastOnly)
	assert.Equal(t, room.PrivateRoom, r.Type)
	assert.Nil(t, r.DeletedAt)
}