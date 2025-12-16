package chat

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// mockWebSocketServer creates a test WebSocket server
func mockWebSocketServer(t *testing.T, requireAuth bool, respondWithAck bool) *httptest.Server {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if requireAuth {
			apiKey := r.Header.Get("Authorization")
			if apiKey != "valid-api-key" {
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Logf("Error upgrading connection: %v", err)
			return
		}
		defer conn.Close()

		for {
			messageType, _, err := conn.ReadMessage()
			if err != nil {
				if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
					t.Logf("Error reading message: %v", err)
				}
				break
			}

			if respondWithAck {
				err = conn.WriteMessage(messageType, []byte("ack"))
				if err != nil {
					t.Logf("Error writing message: %v", err)
					break
				}
			}
		}
	})

	return httptest.NewServer(handler)
}

func TestNewChat_Success(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Expected no error, got: %v", err)
	}

	if client == nil {
		t.Fatal("Expected client to be non-nil")
	}

	if client.config.APIKey != config.APIKey {
		t.Errorf("Expected APIKey %s, got %s", config.APIKey, client.config.APIKey)
	}

	if client.config.Endpoint != config.Endpoint {
		t.Errorf("Expected Endpoint %s, got %s", config.Endpoint, client.config.Endpoint)
	}

	if client.conn == nil {
		t.Error("Expected connection to be non-nil")
	}

	client.Close()
}

func TestNewChat_UnauthorizedError(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "invalid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err == nil {
		t.Fatal("Expected error for invalid API key, got nil")
	}

	if client != nil {
		t.Errorf("Expected client to be nil on error, got: %v", client)
	}

	expectedError := "status: 401"
	if !strings.Contains(err.Error(), expectedError) {
		t.Errorf("Expected error to contain '%s', got: %v", expectedError, err)
	}
}

func TestNewChat_InvalidEndpoint(t *testing.T) {
	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: "ws://invalid-endpoint-that-does-not-exist:9999/ws",
	}

	client, err := NewChat(config)
	if err == nil {
		t.Fatal("Expected error for invalid endpoint, got nil")
	}

	if client != nil {
		t.Errorf("Expected client to be nil on error, got: %v", client)
	}
}

func TestHandleDialError(t *testing.T) {
	tests := []struct {
		name          string
		statusCode    int
		body          string
		expectedError string
	}{
		{
			name:          "Unauthorized error",
			statusCode:    401,
			body:          "Unauthorized",
			expectedError: "status: 401, Unauthorized",
		},
		{
			name:          "Forbidden error",
			statusCode:    403,
			body:          "Forbidden",
			expectedError: "status: 403, Forbidden",
		},
		{
			name:          "Internal server error",
			statusCode:    500,
			body:          "Internal Server Error",
			expectedError: "status: 500, Internal Server Error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.body))
			}))
			defer server.Close()

			resp, err := http.Get(server.URL)
			if err != nil {
				t.Fatalf("Failed to create mock response: %v", err)
			}

			err = handleDialError(resp)
			if err == nil {
				t.Fatal("Expected error, got nil")
			}

			if err.Error() != tt.expectedError {
				t.Errorf("Expected error '%s', got '%s'", tt.expectedError, err.Error())
			}
		})
	}
}

func TestSendMessage_Success(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	err = client.SendMessage("test-channel", "Hello, World!")
	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
}

func TestSendMessage_MultipleMessages(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	messages := []struct {
		channel string
		message string
	}{
		{"channel1", "message1"},
		{"channel2", "message2"},
		{"channel3", "message3"},
	}

	for _, msg := range messages {
		err = client.SendMessage(msg.channel, msg.message)
		if err != nil {
			t.Errorf("Expected no error for message '%s', got: %v", msg.message, err)
		}
	}
}

func TestSendMessage_ClosedConnection(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	client.Close()

	err = client.SendMessage("test-channel", "Hello, World!")
	if err == nil {
		t.Error("Expected error when sending message on closed connection, got nil")
	}
}

func TestClose_Success(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	err = client.Close()
	if err != nil {
		t.Errorf("Expected no error on close, got: %v", err)
	}
}

func TestClose_NilConnection(t *testing.T) {
	client := &Client{
		config: Config{
			APIKey:   "test",
			Endpoint: "ws://localhost:8080/ws",
		},
		conn: nil,
	}

	err := client.Close()
	if err != nil {
		t.Errorf("Expected no error when closing nil connection, got: %v", err)
	}
}
func TestConfig_Fields(t *testing.T) {
	config := Config{
		APIKey:   "test-api-key",
		Endpoint: "ws://localhost:8080/ws",
	}

	if config.APIKey != "test-api-key" {
		t.Errorf("Expected APIKey 'test-api-key', got '%s'", config.APIKey)
	}

	if config.Endpoint != "ws://localhost:8080/ws" {
		t.Errorf("Expected Endpoint 'ws://localhost:8080/ws', got '%s'", config.Endpoint)
	}
}

func TestClient_Fields(t *testing.T) {
	config := Config{
		APIKey:   "test-api-key",
		Endpoint: "ws://localhost:8080/ws",
	}

	client := &Client{
		config: config,
		conn:   nil,
	}

	if client.config.APIKey != config.APIKey {
		t.Errorf("Expected APIKey '%s', got '%s'", config.APIKey, client.config.APIKey)
	}

	if client.config.Endpoint != config.Endpoint {
		t.Errorf("Expected Endpoint '%s', got '%s'", config.Endpoint, client.config.Endpoint)
	}

	if client.conn != nil {
		t.Error("Expected connection to be nil")
	}
}

func TestSendMessage_EmptyChannelAndMessage(t *testing.T) {
	server := mockWebSocketServer(t, true, true)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	config := Config{
		APIKey:   "valid-api-key",
		Endpoint: wsURL,
	}

	client, err := NewChat(config)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	err = client.SendMessage("", "")
	if err != nil {
		t.Errorf("Expected no error with empty channel and message, got: %v", err)
	}
}
