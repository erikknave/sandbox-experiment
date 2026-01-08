package api

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"sandbox-runner/internal/agent"
	"sandbox-runner/internal/docker"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow connections from our frontend
		return true
	},
}

// ChatHandler handles WebSocket chat connections
type ChatHandler struct {
	dockerClient *docker.Client
	mu           sync.Mutex
}

// NewChatHandler creates a new ChatHandler
func NewChatHandler(dockerClient *docker.Client) *ChatHandler {
	return &ChatHandler{dockerClient: dockerClient}
}

// IncomingMessage represents a message from the client
type IncomingMessage struct {
	Type     string              `json:"type"`
	Messages []agent.ChatMessage `json:"messages,omitempty"`
	Content  string              `json:"content,omitempty"`
}

// OutgoingMessage represents a message to the client
type OutgoingMessage struct {
	Type      string           `json:"type"`
	Content   string           `json:"content,omitempty"`
	ToolCalls []agent.ToolCall `json:"tool_calls,omitempty"`
	Error     string           `json:"error,omitempty"`
	Done      bool             `json:"done,omitempty"`
}

// HandleWebSocket handles WebSocket connections for chat
func (h *ChatHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	// Create agent for this session
	agentInstance, err := agent.NewAgent(h.dockerClient)
	if err != nil {
		h.sendError(conn, "Failed to create agent: "+err.Error())
		return
	}
	defer agentInstance.Close()

	// Store the request context for use in chat handling
	ctx := r.Context()

	log.Println("WebSocket client connected")

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var incoming IncomingMessage
		if err := json.Unmarshal(message, &incoming); err != nil {
			h.sendError(conn, "Invalid message format")
			continue
		}

		switch incoming.Type {
		case "chat":
			h.handleChat(ctx, conn, agentInstance, incoming)
		case "ping":
			h.sendMessage(conn, OutgoingMessage{Type: "pong"})
		default:
			h.sendError(conn, "Unknown message type")
		}
	}

	log.Println("WebSocket client disconnected")
}

func (h *ChatHandler) handleChat(ctx context.Context, conn *websocket.Conn, agentInstance *agent.Agent, incoming IncomingMessage) {
	// Build messages list
	var messages []agent.ChatMessage
	if len(incoming.Messages) > 0 {
		messages = incoming.Messages
	} else if incoming.Content != "" {
		messages = []agent.ChatMessage{{Role: "user", Content: incoming.Content}}
	} else {
		h.sendError(conn, "No messages provided")
		return
	}

	// Create response channel
	responseChan := make(chan agent.ChatResponse, 10)

	// Start chat in goroutine
	// Note: Chat() closes the channel and handles errors internally,
	// so we just log any returned error here
	go func() {
		if err := agentInstance.Chat(ctx, messages, responseChan); err != nil {
			log.Printf("Chat error: %v", err)
		}
	}()

	// Stream responses back to client
	for response := range responseChan {
		outgoing := OutgoingMessage{
			Type:      "response",
			Content:   response.Message,
			ToolCalls: response.ToolCalls,
			Done:      response.Done,
		}
		h.sendMessage(conn, outgoing)
	}
}

func (h *ChatHandler) sendMessage(conn *websocket.Conn, msg OutgoingMessage) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if err := conn.WriteJSON(msg); err != nil {
		log.Printf("WebSocket write error: %v", err)
	}
}

func (h *ChatHandler) sendError(conn *websocket.Conn, errMsg string) {
	h.sendMessage(conn, OutgoingMessage{
		Type:  "error",
		Error: errMsg,
	})
}
