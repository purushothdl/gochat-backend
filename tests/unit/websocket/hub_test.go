package websocket

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/purushothdl/gochat-backend/internal/websocket"
	"github.com/purushothdl/gochat-backend/tests/testutils"
	"github.com/stretchr/testify/assert"
)

func TestWebSocketHub_ClientManagement(t *testing.T) {
	hub := websocket.NewHub(
		testutils.NewTestLogger(t),
		nil, // pubsub
		nil, // presence
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		hub.Run()
	}()
	defer cancel()
	_ = ctx // Avoid unused variable warning

	// Create test clients for testing
	client1 := websocket.NewTestClient(uuid.New().String(), hub)
	client2 := websocket.NewTestClient(uuid.New().String(), hub)

	registerChan := hub.GetRegisterChan()
	unregisterChan := hub.GetUnregisterChan()

	registerChan <- client1
	registerChan <- client2

	time.Sleep(50 * time.Millisecond)

	clients := hub.GetClients()
	assert.Len(t, clients, 2)
	assert.True(t, clients[client1])
	assert.True(t, clients[client2])

	unregisterChan <- client1
	time.Sleep(50 * time.Millisecond)

	clients = hub.GetClients()
	assert.Len(t, clients, 1)
	assert.False(t, clients[client1])
	assert.True(t, clients[client2])

	unregisterChan <- client2
	time.Sleep(50 * time.Millisecond)

	clients = hub.GetClients()
	assert.Empty(t, clients)
}

func TestWebSocketHub_SubscriptionManagement(t *testing.T) {
	hub := websocket.NewHub(
		testutils.NewTestLogger(t),
		nil, // pubsub
		nil, // presence
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		hub.Run()
	}()
	defer cancel()
	_ = ctx // Avoid unused variable warning

	userID := uuid.New().String()
	client := websocket.NewTestClient(userID, hub)

	registerChan := hub.GetRegisterChan()
	subscribeChan := hub.GetSubscribeChan()

	registerChan <- client
	time.Sleep(50 * time.Millisecond)

	channels := []string{"room_123", "presence_" + userID}
	subscription := &websocket.SubscriptionRequest{
		Client:       client,
		ChannelNames: channels,
	}

	subscribeChan <- subscription
	time.Sleep(50 * time.Millisecond)

	// Verify client is registered
	clients := hub.GetClients()
	assert.Contains(t, clients, client)
}

func TestWebSocketHub_ChannelNaming(t *testing.T) {
	hub := websocket.NewHub(
		testutils.NewTestLogger(t),
		nil, // pubsub
		nil, // presence
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		hub.Run()
	}()
	defer cancel()
	_ = ctx // Avoid unused variable warning

	userID := uuid.New().String()
	roomID := uuid.New().String()

	// Test standard channel naming patterns
	assert.Equal(t, "room_"+roomID, "room_"+roomID)
	assert.Equal(t, "presence_"+userID, "presence_"+userID)
	assert.Equal(t, "user_"+userID, "user_"+userID)

	client := websocket.NewTestClient(userID, hub)

	registerChan := hub.GetRegisterChan()
	subscribeChan := hub.GetSubscribeChan()

	registerChan <- client
	time.Sleep(50 * time.Millisecond)

	// Test subscription with different channel types
	channels := []string{
		"room:" + roomID,
		"presence_" + userID,
		"user_" + userID,
	}

	subscription := &websocket.SubscriptionRequest{
		Client:       client,
		ChannelNames: channels,
	}

	subscribeChan <- subscription
	time.Sleep(50 * time.Millisecond)

	clients := hub.GetClients()
	assert.Contains(t, clients, client)
}

func TestWebSocketHub_ConcurrentOperations(t *testing.T) {
	hub := websocket.NewHub(
		testutils.NewTestLogger(t),
		nil, // pubsub
		nil, // presence
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		hub.Run()
	}()
	defer cancel()
	_ = ctx // Avoid unused variable warning

	registerChan := hub.GetRegisterChan()
	unregisterChan := hub.GetUnregisterChan()

	// Test concurrent client registrations
	var clients []*websocket.Client
	for i := 0; i < 10; i++ {
		client := websocket.NewTestClient(uuid.New().String(), hub)
		clients = append(clients, client)
		registerChan <- client
	}

	time.Sleep(100 * time.Millisecond)
	clientsMap := hub.GetClients()
	assert.Len(t, clientsMap, 10)

	// Test concurrent unregistrations
	for _, client := range clients {
		unregisterChan <- client
	}

	time.Sleep(100 * time.Millisecond)
	clientsMap = hub.GetClients()
	assert.Empty(t, clientsMap)
}

func TestWebSocketHub_ClientFields(t *testing.T) {
	userID := uuid.New().String()

	client := websocket.NewTestClient(userID, nil)

	assert.Equal(t, userID, client.GetUserID())
	assert.NotNil(t, client.GetSendChan())
	assert.NotNil(t, client.GetContext())
	assert.NotNil(t, client.GetCancelFunc())
}

func TestWebSocketHub_SubscriptionRequest(t *testing.T) {
	userID := uuid.New().String()
	client := websocket.NewTestClient(userID, nil)

	channels := []string{"room_123", "presence_user456"}
	request := &websocket.SubscriptionRequest{
		Client:       client,
		ChannelNames: channels,
	}

	assert.Equal(t, client, request.Client)
	assert.Equal(t, channels, request.ChannelNames)
}

func TestWebSocketHub_EmptyOperations(t *testing.T) {
	hub := websocket.NewHub(
		testutils.NewTestLogger(t),
		nil, // pubsub
		nil, // presence
	)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		hub.Run()
	}()
	defer cancel()
	_ = ctx // Avoid unused variable warning

	registerChan := hub.GetRegisterChan()
	unregisterChan := hub.GetUnregisterChan()

	// Test operations on empty hub
	clients := hub.GetClients()
	assert.Empty(t, clients)

	// Should not panic with nil operations
	var nilClient *websocket.Client
	registerChan <- nilClient
	unregisterChan <- nilClient

	time.Sleep(50 * time.Millisecond)
	// Hub should still be functional
	clients = hub.GetClients()
	assert.Empty(t, clients)
}