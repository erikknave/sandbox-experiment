package agent

import (
	"context"
	"fmt"
	"strings"

	"sandbox-runner/internal/docker"

	"google.golang.org/genai"
)

// ToolExecutor handles the execution of agent tools
type ToolExecutor struct {
	dockerClient *docker.Client
}

// NewToolExecutor creates a new ToolExecutor
func NewToolExecutor(dockerClient *docker.Client) *ToolExecutor {
	return &ToolExecutor{dockerClient: dockerClient}
}

// GetTools returns the tool definitions for Gemini
func GetTools() []*genai.Tool {
	return []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "terminal",
					Description: "Execute a shell command in the container terminal. You have full access to the container's shell. Use standard Unix commands like cat, ls, grep, sed, echo, etc. The Next.js project is at /app. Commands run with sh -c.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"command": {
								Type:        genai.TypeString,
								Description: "The shell command to execute. Can be any valid shell command or pipeline.",
							},
							"background": {
								Type:        genai.TypeBoolean,
								Description: "If true, run the command in the background without waiting for output. Use this for long-running processes like dev servers (npm run dev), watch commands, or any process that runs indefinitely.",
							},
						},
						Required: []string{"command"},
					},
				},
				{
					Name:        "grep",
					Description: "A powerful search tool built on ripgrep. Search for a pattern in files within a path.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"pattern": {
								Type:        genai.TypeString,
								Description: "The regular expression pattern to search for in file contents.",
							},
							"path": {
								Type:        genai.TypeString,
								Description: "File or directory to search in. Defaults to /app.",
							},
						},
						Required: []string{"pattern"},
					},
				},
				{
					Name:        "read_file",
					Description: "Read the content of a file from the container's filesystem.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"target_file": {
								Type:        genai.TypeString,
								Description: "The path of the file to read, relative to /app or absolute.",
							},
						},
						Required: []string{"target_file"},
					},
				},
				{
					Name:        "write",
					Description: "Write a file to the container's filesystem. Overwrites existing files.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"file_path": {
								Type:        genai.TypeString,
								Description: "The path to the file to modify, relative to /app or absolute.",
							},
							"contents": {
								Type:        genai.TypeString,
								Description: "The contents of the file to write.",
							},
						},
						Required: []string{"file_path", "contents"},
					},
				},
				{
					Name:        "search_replace",
					Description: "Replaces text within a file using exact literal matches and context.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"file_path": {
								Type:        genai.TypeString,
								Description: "The path to the file to modify, relative to /app or absolute.",
							},
							"old_string": {
								Type:        genai.TypeString,
								Description: "The exact literal text to replace.",
							},
							"new_string": {
								Type:        genai.TypeString,
								Description: "The exact literal text to replace it with.",
							},
							"replace_all": {
								Type:        genai.TypeBoolean,
								Description: "If true, replace all occurrences of old_string.",
							},
						},
						Required: []string{"file_path", "old_string", "new_string"},
					},
				},
				{
					Name:        "delete_file",
					Description: "Deletes a file at the specified path in the container.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"target_file": {
								Type:        genai.TypeString,
								Description: "The path of the file to delete, relative to /app or absolute.",
							},
							"explanation": {
								Type:        genai.TypeString,
								Description: "One sentence explanation as to why this file is being deleted.",
							},
						},
						Required: []string{"target_file", "explanation"},
					},
				},
				{
					Name:        "list_dir",
					Description: "Lists files and directories in a given path in the container.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"target_directory": {
								Type:        genai.TypeString,
								Description: "Path to directory to list contents of, relative to /app or absolute.",
							},
						},
						Required: []string{"target_directory"},
					},
				},
				{
					Name:        "glob_file_search",
					Description: "Search for files matching a glob pattern in the container.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"glob_pattern": {
								Type:        genai.TypeString,
								Description: "The glob pattern to match files against (e.g. '**/*.ts').",
							},
							"target_directory": {
								Type:        genai.TypeString,
								Description: "Path to directory to search in, relative to /app or absolute.",
							},
						},
						Required: []string{"glob_pattern"},
					},
				},
				{
					Name:        "read_lints",
					Description: "Read and display linter errors from the workspace.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"paths": {
								Type:        genai.TypeArray,
								Items:       &genai.Schema{Type: genai.TypeString},
								Description: "Optional. Array of paths to files or directories to read linter errors for.",
							},
						},
					},
				},
			},
		},
	}
}

// ExecuteTool executes a tool call and returns the result
func (e *ToolExecutor) ExecuteTool(ctx context.Context, call *genai.FunctionCall) (string, error) {
	switch call.Name {
	case "terminal":
		return e.terminal(ctx, call.Args)
	case "grep":
		return e.grep(ctx, call.Args)
	case "read_file":
		return e.read_file(ctx, call.Args)
	case "write":
		return e.write(ctx, call.Args)
	case "search_replace":
		return e.search_replace(ctx, call.Args)
	case "delete_file":
		return e.delete_file(ctx, call.Args)
	case "list_dir":
		return e.list_dir(ctx, call.Args)
	case "glob_file_search":
		return e.glob_file_search(ctx, call.Args)
	case "read_lints":
		return e.read_lints(ctx, call.Args)
	default:
		return "", fmt.Errorf("unknown tool: %s", call.Name)
	}
}

func (e *ToolExecutor) terminal(ctx context.Context, args map[string]any) (string, error) {
	command, ok := args["command"].(string)
	if !ok || command == "" {
		return "Error: command is required", nil
	}

	// Check if this should run in background
	background, _ := args["background"].(bool)

	if background {
		err := e.dockerClient.ExecCommandDetached(ctx, command)
		if err != nil {
			return fmt.Sprintf("Error starting background process: %v", err), nil
		}
		return fmt.Sprintf("Started in background: %s", command), nil
	}

	output, err := e.dockerClient.ExecCommand(ctx, command)
	if err != nil {
		return fmt.Sprintf("Error: %v", err), nil
	}

	if output == "" {
		return "(no output)", nil
	}

	// Limit output to prevent huge responses
	if len(output) > 10000 {
		return output[:10000] + "\n... (output truncated)", nil
	}

	return output, nil
}

func (e *ToolExecutor) grep(ctx context.Context, args map[string]any) (string, error) {
	pattern, _ := args["pattern"].(string)
	path, _ := args["path"].(string)
	return e.dockerClient.GrepFiles(ctx, pattern, path)
}

func (e *ToolExecutor) read_file(ctx context.Context, args map[string]any) (string, error) {
	targetFile, _ := args["target_file"].(string)
	return e.dockerClient.ReadFile(ctx, targetFile)
}

func (e *ToolExecutor) write(ctx context.Context, args map[string]any) (string, error) {
	filePath, _ := args["file_path"].(string)
	contents, _ := args["contents"].(string)
	err := e.dockerClient.WriteFile(ctx, filePath, contents)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Successfully wrote to %s", filePath), nil
}

func (e *ToolExecutor) search_replace(ctx context.Context, args map[string]any) (string, error) {
	filePath, _ := args["file_path"].(string)
	oldString, _ := args["old_string"].(string)
	newString, _ := args["new_string"].(string)
	replaceAll, _ := args["replace_all"].(bool)
	err := e.dockerClient.SearchReplace(ctx, filePath, oldString, newString, replaceAll)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Successfully replaced text in %s", filePath), nil
}

func (e *ToolExecutor) delete_file(ctx context.Context, args map[string]any) (string, error) {
	targetFile, _ := args["target_file"].(string)
	output, err := e.dockerClient.ExecCommand(ctx, fmt.Sprintf("rm '%s'", targetFile))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Successfully deleted %s. %s", targetFile, output), nil
}

func (e *ToolExecutor) list_dir(ctx context.Context, args map[string]any) (string, error) {
	targetDirectory, _ := args["target_directory"].(string)
	files, err := e.dockerClient.ListFiles(ctx, targetDirectory)
	if err != nil {
		return "", err
	}
	var res strings.Builder
	for _, f := range files {
		typeStr := "F"
		if f.IsDir {
			typeStr = "D"
		}
		res.WriteString(fmt.Sprintf("%s %s (%d bytes, %s)\n", typeStr, f.Name, f.Size, f.ModTime))
	}
	if res.Len() == 0 {
		return "(empty directory)", nil
	}
	return res.String(), nil
}

func (e *ToolExecutor) glob_file_search(ctx context.Context, args map[string]any) (string, error) {
	globPattern, _ := args["glob_pattern"].(string)
	targetDirectory, _ := args["target_directory"].(string)
	if targetDirectory == "" {
		targetDirectory = "/app"
	}
	// Use find to simulate glob search
	output, err := e.dockerClient.ExecCommand(ctx, fmt.Sprintf("find %s -path '%s' -not -path '*/node_modules/*'", targetDirectory, globPattern))
	if err != nil {
		return "", err
	}
	return output, nil
}

func (e *ToolExecutor) read_lints(ctx context.Context, args map[string]any) (string, error) {
	// Try to run npm run lint in the project directory
	output, err := e.dockerClient.ExecCommand(ctx, "cd /app && npm run lint")
	if err != nil {
		return fmt.Sprintf("Linter error: %v\nOutput: %s", err, output), nil
	}
	return output, nil
}
