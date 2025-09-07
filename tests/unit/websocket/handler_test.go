package websocket

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	ws "github.com/gorilla/websocket"
	"github.com/purushothdl/gochat-backend/internal/websocket"
	"github.com/purushothdl/gochat-backend/tests/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebSocketHandler_OriginCheck(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Security.WebSocketOrigins = []string{"http://localhost:3000"}

	upgrader := websocket.NewUpgrader(cfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer server.Close()

	t.Run("Valid origin", func(t *testing.T) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		headers := http.Header{
			"Origin": []string{"http://localhost:3000"},
		}

		conn, _, err := ws.DefaultDialer.Dial(url, headers)
		require.NoError(t, err)
		conn.Close()
	})

	t.Run("Invalid origin", func(t *testing.T) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		headers := http.Header{
			"Origin": []string{"http://malicious.com"},
		}

		_, _, err := ws.DefaultDialer.Dial(url, headers)
		assert.Error(t, err)
	})
}

func TestWebSocketHandler_MultipleOrigins(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Security.WebSocketOrigins = []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8081",
	}

	upgrader := websocket.NewUpgrader(cfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer server.Close()

	validOrigins := []string{
		"http://localhost:3000",
		"http://localhost:5173",
		"http://localhost:8081",
	}

	for _, origin := range validOrigins {
		t.Run("Valid origin: "+origin, func(t *testing.T) {
			url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
			headers := http.Header{
				"Origin": []string{origin},
			}

			conn, _, err := ws.DefaultDialer.Dial(url, headers)
			require.NoError(t, err)
			conn.Close()
		})
	}

	t.Run("Invalid origin", func(t *testing.T) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		headers := http.Header{
			"Origin": []string{"http://invalid.com"},
		}

		_, _, err := ws.DefaultDialer.Dial(url, headers)
		assert.Error(t, err)
	})
}

func TestWebSocketHandler_NoOrigin(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Security.WebSocketOrigins = []string{"http://localhost:3000"}

	upgrader := websocket.NewUpgrader(cfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	// No Origin header
	_, _, err := ws.DefaultDialer.Dial(url, nil)
	assert.Error(t, err)
}

func TestWebSocketHandler_DevelopmentMode(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Server.Env = "development"
	cfg.Security.WebSocketOrigins = []string{"*"}

	upgrader := websocket.NewUpgrader(cfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer server.Close()

	// In development mode, should allow any origin
	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
	headers := http.Header{
		"Origin": []string{"http://any-origin.com"},
	}

	conn, _, err := ws.DefaultDialer.Dial(url, headers)
	require.NoError(t, err)
	conn.Close()
}

func TestWebSocketHandler_ProductionMode(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Server.Env = "production"
	cfg.Security.WebSocketOrigins = []string{"https://production.com"}

	upgrader := websocket.NewUpgrader(cfg)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
	}))
	defer server.Close()

	t.Run("Valid production origin", func(t *testing.T) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		headers := http.Header{
			"Origin": []string{"https://production.com"},
		}

		conn, _, err := ws.DefaultDialer.Dial(url, headers)
		require.NoError(t, err)
		conn.Close()
	})

	t.Run("Invalid production origin", func(t *testing.T) {
		url := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"
		headers := http.Header{
			"Origin": []string{"http://localhost:3000"},
		}

		_, _, err := ws.DefaultDialer.Dial(url, headers)
		assert.Error(t, err)
	})
}

func TestWebSocketHandler_UpgraderConfiguration(t *testing.T) {
	cfg := testutils.NewTestConfig()
	cfg.Security.WebSocketOrigins = []string{"http://localhost:3000"}

	upgrader := websocket.NewUpgrader(cfg)

	assert.NotNil(t, upgrader)
	assert.NotNil(t, upgrader.CheckOrigin)
}

func TestWebSocketHandler_HandlerCreation(t *testing.T) {
	cfg := testutils.NewTestConfig()
	hub := websocket.NewHub(testutils.NewTestLogger(t), nil, nil)
	handler := websocket.NewHandler(hub, cfg, testutils.NewTestLogger(t))

	assert.NotNil(t, handler)
}