package agent

import (
	"context"
	"fmt"
	"log"
	"os"

	"sandbox-runner/internal/docker"

	"google.golang.org/genai"
)

// Agent wraps the Gemini client and tool executor
type Agent struct {
	client       *genai.Client
	modelName    string
	config       *genai.GenerateContentConfig
	toolExecutor *ToolExecutor
}

// NewAgent creates a new Gemini agent
func NewAgent(dockerClient *docker.Client) (*Agent, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY environment variable not set")
	}

	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create Gemini client: %w", err)
	}

	systemInstruction := `You are a coding assistant with terminal and file access to a Docker container running a Next.js project.

PROJECT LOCATION: /app

TOOLS:
1. terminal(command, background?)
   - command: The shell command to run
   - background: Set to true for long-running processes (dev servers, watch commands)

2. grep(pattern, path?)
   - pattern: Regex pattern to search for in file contents
   - path: Directory or file to search in (defaults to project root)

3. read_file(target_file)
   - target_file: Path to the file to read

4. write(file_path, contents)
   - file_path: Path to write the file to
   - contents: Full content of the file

5. search_replace(file_path, old_string, new_string, replace_all?)
   - file_path: Path to the file to modify
   - old_string: Exact literal text to replace
   - new_string: Exact literal text to replace with
   - replace_all: If true, replaces all occurrences

6. delete_file(target_file, explanation)
   - target_file: Path to the file to delete
   - explanation: Why the file is being deleted

7. list_dir(target_directory)
   - target_directory: Path to list files from

8. glob_file_search(glob_pattern, target_directory?)
   - glob_pattern: Pattern to match files (e.g. "**/*.ts")
   - target_directory: Optional directory to search in

9. read_lints(paths?)
   - paths: Optional list of paths to check for linting errors

GIT IS AVAILABLE:
- Git is installed and initialized in /app
- Use git commands via terminal tool: git status, git diff, etc.

TIPS:
- For long-running processes (npm run dev), set background: true
- Exclude node_modules from searches: --exclude-dir=node_modules
- Use search_replace for small targeted changes
- Use write for creating new files or large changes`

	config := &genai.GenerateContentConfig{
		SystemInstruction: &genai.Content{
			Parts: []*genai.Part{
				{Text: systemInstruction},
			},
		},
		Tools: GetTools(),
	}

	return &Agent{
		client:       client,
		modelName:    "gemini-2.5-flash",
		config:       config,
		toolExecutor: NewToolExecutor(dockerClient),
	}, nil
}

// Close closes the Gemini client - no-op for new SDK as it doesn't require explicit close
func (a *Agent) Close() error {
	return nil
}

// ChatMessage represents a message in the chat
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ToolCall represents a tool call made by the agent
type ToolCall struct {
	Name   string         `json:"name"`
	Args   map[string]any `json:"args"`
	Result string         `json:"result"`
}

// ChatResponse represents a response from the agent
type ChatResponse struct {
	Message   string     `json:"message"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	Done      bool       `json:"done"`
}

// Chat sends a message to the agent and returns responses via a channel
func (a *Agent) Chat(ctx context.Context, messages []ChatMessage, responseChan chan<- ChatResponse) error {
	defer close(responseChan)

	// Convert messages to Gemini format for history
	var history []*genai.Content
	for _, msg := range messages[:len(messages)-1] {
		role := "user"
		if msg.Role == "assistant" {
			role = "model"
		}
		history = append(history, &genai.Content{
			Role:  role,
			Parts: []*genai.Part{{Text: msg.Content}},
		})
	}

	// Create chat session with history
	chat, err := a.client.Chats.Create(ctx, a.modelName, a.config, history)
	if err != nil {
		return fmt.Errorf("failed to create chat session: %w", err)
	}

	// Get the last message
	lastMessage := messages[len(messages)-1].Content

	// Send message and handle response
	if err := a.handleResponse(ctx, chat, lastMessage, responseChan); err != nil {
		// Send error to client before closing channel
		responseChan <- ChatResponse{
			Message: "Error: " + err.Error(),
			Done:    true,
		}
		return err
	}
	return nil
}

func (a *Agent) handleResponse(ctx context.Context, chat *genai.Chat, message string, responseChan chan<- ChatResponse) error {
	resp, err := chat.SendMessage(ctx, genai.Part{Text: message})
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	const maxIterations = 20
	const maxStopWithCalls = 50
	iterationCount := 0
	stopWithCallsCount := 0

	// Process response
	for {
		iterationCount++
		if iterationCount > maxIterations {
			log.Printf("Maximum tool call iterations (%d) reached, stopping to prevent infinite loop", maxIterations)
			responseChan <- ChatResponse{
				Message: "Maximum tool call limit reached. The agent may be stuck in a loop.",
				Done:    true,
			}
			return fmt.Errorf("maximum tool call iterations reached")
		}

		var toolCalls []ToolCall
		var textContent string
		var functionCalls []*genai.FunctionCall
		var finishReason genai.FinishReason

		// Extract content from response
		for _, candidate := range resp.Candidates {
			if candidate.FinishReason != "" {
				finishReason = candidate.FinishReason
			}

			if candidate.Content != nil {
				for _, part := range candidate.Content.Parts {
					if part.Text != "" {
						textContent += part.Text
					}
					if part.FunctionCall != nil {
						functionCalls = append(functionCalls, part.FunctionCall)
					}
				}
			}
		}

		// If there are function calls, execute them
		if len(functionCalls) > 0 {
			// Log what commands are being executed
			for _, call := range functionCalls {
				if cmd, ok := call.Args["command"].(string); ok {
					log.Printf("Iteration %d/%d - Executing tool: %s (command: %s)", iterationCount, maxIterations, call.Name, cmd)
				} else {
					log.Printf("Iteration %d/%d - Executing tool: %s", iterationCount, maxIterations, call.Name)
				}
			}

			// If FinishReasonStop comes with function calls, it's unusual - track and break if it happens too often
			if finishReason == genai.FinishReasonStop {
				stopWithCallsCount++
				log.Printf("WARNING: FinishReasonStop received with function calls (count: %d/%d) - this may indicate the model is stuck", stopWithCallsCount, maxStopWithCalls)
				if stopWithCallsCount >= maxStopWithCalls {
					log.Printf("Breaking loop: FinishReasonStop with function calls occurred %d times", stopWithCallsCount)
					responseChan <- ChatResponse{
						Message: "Agent appears to be stuck in a loop. Stopping execution.",
						Done:    true,
					}
					return fmt.Errorf("finish reason stop with function calls occurred %d times", stopWithCallsCount)
				}
			} else {
				// Reset counter if we get a different finish reason
				stopWithCallsCount = 0
			}

			var functionResponseParts []genai.Part

			for _, call := range functionCalls {
				// Build a descriptive message for the user
				var statusMsg string
				if cmd, ok := call.Args["command"].(string); ok {
					// Truncate long commands for display
					if len(cmd) > 100 {
						cmd = cmd[:100] + "..."
					}
					if bg, ok := call.Args["background"].(bool); ok && bg {
						statusMsg = fmt.Sprintf("Running (background): %s", cmd)
					} else {
						statusMsg = fmt.Sprintf("Running: %s", cmd)
					}
				} else {
					statusMsg = fmt.Sprintf("Calling: %s", call.Name)
				}

				// Send tool call notification
				responseChan <- ChatResponse{
					Message: statusMsg,
					ToolCalls: []ToolCall{{
						Name: call.Name,
						Args: call.Args,
					}},
				}

				// Execute the tool
				result, err := a.toolExecutor.ExecuteTool(ctx, call)
				if err != nil {
					result = fmt.Sprintf("Error: %v", err)
				}

				toolCalls = append(toolCalls, ToolCall{
					Name:   call.Name,
					Args:   call.Args,
					Result: result,
				})

				functionResponseParts = append(functionResponseParts, genai.Part{
					FunctionResponse: &genai.FunctionResponse{
						Name:     call.Name,
						Response: map[string]any{"result": result},
					},
				})
			}

			// Send tool results back to Gemini
			resp, err = chat.SendMessage(ctx, functionResponseParts...)
			if err != nil {
				return fmt.Errorf("failed to send function response: %w", err)
			}

			// Continue processing the new response
			continue
		}

		// Check finish reason to determine if model is truly done
		log.Printf("Final response - Text: %d chars, ToolCalls: %d, FinishReason: %v",
			len(textContent), len(toolCalls), finishReason)

		switch finishReason {
		case genai.FinishReasonStop:
			// Model finished naturally
			if textContent != "" {
				responseChan <- ChatResponse{
					Message:   textContent,
					ToolCalls: toolCalls,
					Done:      true,
				}
			}
			return nil

		case genai.FinishReasonMaxTokens:
			// Model hit token limit - send what we have and prompt continuation
			log.Printf("Model hit max tokens, prompting for continuation")
			if textContent != "" {
				responseChan <- ChatResponse{
					Message:   textContent,
					ToolCalls: toolCalls,
					Done:      false,
				}
			}
			// Ask model to continue
			resp, err = chat.SendMessage(ctx, genai.Part{Text: "Please continue."})
			if err != nil {
				return fmt.Errorf("failed to send continuation request: %w", err)
			}
			continue

		default:
			// For other reasons (safety, recitation, unspecified, etc.) - finish up
			if textContent != "" {
				responseChan <- ChatResponse{
					Message:   textContent,
					ToolCalls: toolCalls,
					Done:      true,
				}
			}
			return nil
		}
	}
}
