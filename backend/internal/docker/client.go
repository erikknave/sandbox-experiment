package docker

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"
	"github.com/docker/go-connections/nat"
)

const (
	ContainerName = "sandbox-nextjs"
	BaseImage     = "node:20"
	WorkDir       = "/app"
	AppDir        = "/app"
)

// Client wraps the Docker SDK client
type Client struct {
	cli         *client.Client
	containerID string
	mu          sync.RWMutex
}

// NewClient creates a new Docker client
func NewClient() (*Client, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, fmt.Errorf("failed to create docker client: %w", err)
	}

	return &Client{cli: cli}, nil
}

// Close closes the Docker client
func (c *Client) Close() error {
	return c.cli.Close()
}

// GetContainerID returns the current container ID
func (c *Client) GetContainerID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.containerID
}

// ContainerStatus represents the status of the container
type ContainerStatus struct {
	Running     bool   `json:"running"`
	ContainerID string `json:"container_id,omitempty"`
	Status      string `json:"status"`
}

// GetStatus returns the current container status
func (c *Client) GetStatus(ctx context.Context) (*ContainerStatus, error) {
	c.mu.RLock()
	containerID := c.containerID
	c.mu.RUnlock()

	if containerID == "" {
		// Try to find existing container by name
		containers, err := c.cli.ContainerList(ctx, container.ListOptions{All: true})
		if err != nil {
			return nil, err
		}

		for _, cont := range containers {
			for _, name := range cont.Names {
				if name == "/"+ContainerName {
					c.mu.Lock()
					c.containerID = cont.ID
					c.mu.Unlock()
					return &ContainerStatus{
						Running:     cont.State == "running",
						ContainerID: cont.ID[:12],
						Status:      cont.State,
					}, nil
				}
			}
		}

		return &ContainerStatus{
			Running: false,
			Status:  "not_created",
		}, nil
	}

	inspect, err := c.cli.ContainerInspect(ctx, containerID)
	if err != nil {
		return &ContainerStatus{
			Running: false,
			Status:  "not_found",
		}, nil
	}

	return &ContainerStatus{
		Running:     inspect.State.Running,
		ContainerID: containerID[:12],
		Status:      inspect.State.Status,
	}, nil
}

// StartContainer creates and starts the sandbox container
func (c *Client) StartContainer(ctx context.Context) error {
	// Check if container already exists
	status, err := c.GetStatus(ctx)
	if err != nil {
		return err
	}

	if status.Running {
		return nil // Already running
	}

	if status.Status != "not_created" && status.Status != "not_found" {
		// Container exists but not running, start it
		c.mu.RLock()
		containerID := c.containerID
		c.mu.RUnlock()

		if containerID != "" {
			return c.cli.ContainerStart(ctx, containerID, container.StartOptions{})
		}
	}

	// Pull the image first
	reader, err := c.cli.ImagePull(ctx, BaseImage, image.PullOptions{})
	if err != nil {
		return fmt.Errorf("failed to pull image: %w", err)
	}
	io.Copy(io.Discard, reader)
	reader.Close()

	// Create container
	resp, err := c.cli.ContainerCreate(ctx,
		&container.Config{
			Image:      BaseImage,
			Cmd:        []string{"sh", "-c", "tail -f /dev/null"},
			WorkingDir: WorkDir,
			Tty:        true,
			ExposedPorts: nat.PortSet{
				"3000/tcp": struct{}{},
			},
		},
		&container.HostConfig{
			PortBindings: nat.PortMap{
				"3000/tcp": []nat.PortBinding{
					{HostIP: "0.0.0.0", HostPort: "3000"},
				},
			},
		},
		nil, nil, ContainerName,
	)
	if err != nil {
		return fmt.Errorf("failed to create container: %w", err)
	}

	c.mu.Lock()
	c.containerID = resp.ID
	c.mu.Unlock()

	// Start container
	if err := c.cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		return fmt.Errorf("failed to start container: %w", err)
	}

	// Initialize the Next.js project
	go c.initializeNextJS(context.Background())

	return nil
}

// initializeNextJS creates a new Next.js project in the container
func (c *Client) initializeNextJS(ctx context.Context) error {
	// Install git if not already installed (node:20 may already have it)
	// Suppress errors - if git is already installed, this will just update package list
	c.ExecCommand(ctx, "apt-get update -qq && apt-get install -y git >/dev/null 2>&1 || true")

	// Create the app directory
	_, err := c.ExecCommand(ctx, "mkdir -p "+AppDir)
	if err != nil {
		return err
	}

	// Run create-next-app
	_, err = c.ExecCommand(ctx, fmt.Sprintf(
		"cd %s && npx --yes create-next-app@latest . --typescript --tailwind --eslint --app --no-src-dir --import-alias '@/*' --yes",
		AppDir,
	))
	if err != nil {
		return err
	}

	// Initialize git repository in the app directory
	c.ExecCommand(ctx, fmt.Sprintf("cd %s && git init && git config user.name 'Agent' && git config user.email 'agent@localhost'", AppDir))

	// Start the dev server in the background
	c.ExecCommandDetached(ctx, fmt.Sprintf("cd %s && npm run dev", AppDir))

	return nil
}

// StopContainer stops the sandbox container
func (c *Client) StopContainer(ctx context.Context) error {
	c.mu.RLock()
	containerID := c.containerID
	c.mu.RUnlock()

	if containerID == "" {
		return nil
	}

	timeout := 10
	return c.cli.ContainerStop(ctx, containerID, container.StopOptions{Timeout: &timeout})
}

// RemoveContainer removes the sandbox container
func (c *Client) RemoveContainer(ctx context.Context) error {
	c.mu.Lock()
	containerID := c.containerID
	c.containerID = ""
	c.mu.Unlock()

	if containerID == "" {
		return nil
	}

	return c.cli.ContainerRemove(ctx, containerID, container.RemoveOptions{Force: true})
}

// ExecCommand runs a command in the container and returns the output
func (c *Client) ExecCommand(ctx context.Context, cmd string) (string, error) {
	c.mu.RLock()
	containerID := c.containerID
	c.mu.RUnlock()

	if containerID == "" {
		return "", fmt.Errorf("container not running")
	}

	execConfig := container.ExecOptions{
		Cmd:          []string{"sh", "-c", cmd},
		AttachStdout: true,
		AttachStderr: true,
	}

	execResp, err := c.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return "", fmt.Errorf("failed to create exec: %w", err)
	}

	attachResp, err := c.cli.ContainerExecAttach(ctx, execResp.ID, container.ExecAttachOptions{})
	if err != nil {
		return "", fmt.Errorf("failed to attach exec: %w", err)
	}
	defer attachResp.Close()

	// Use stdcopy to properly demultiplex Docker's multiplexed stream
	var stdout, stderr bytes.Buffer
	_, err = stdcopy.StdCopy(&stdout, &stderr, attachResp.Reader)
	if err != nil {
		return "", fmt.Errorf("failed to read output: %w", err)
	}

	// Wait for exec to complete
	for {
		inspect, err := c.cli.ContainerExecInspect(ctx, execResp.ID)
		if err != nil {
			return "", err
		}
		if !inspect.Running {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}

	// Combine stdout and stderr, prefer stdout
	result := stdout.String()
	if result == "" {
		result = stderr.String()
	}
	result = strings.TrimSpace(result)

	return result, nil
}

// ExecCommandDetached runs a command in the container without waiting for output
func (c *Client) ExecCommandDetached(ctx context.Context, cmd string) error {
	c.mu.RLock()
	containerID := c.containerID
	c.mu.RUnlock()

	if containerID == "" {
		return fmt.Errorf("container not running")
	}

	execConfig := container.ExecOptions{
		Cmd:    []string{"sh", "-c", cmd},
		Detach: true,
	}

	execResp, err := c.cli.ContainerExecCreate(ctx, containerID, execConfig)
	if err != nil {
		return fmt.Errorf("failed to create exec: %w", err)
	}

	return c.cli.ContainerExecStart(ctx, execResp.ID, container.ExecStartOptions{Detach: true})
}

// FileInfo represents information about a file or directory
type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	IsDir   bool   `json:"is_dir"`
	Size    int64  `json:"size"`
	ModTime string `json:"mod_time"`
}

// ListFiles lists files in a directory
func (c *Client) ListFiles(ctx context.Context, path string) ([]FileInfo, error) {
	if path == "" {
		path = AppDir
	}

	// Use ls with specific format for parsing
	output, err := c.ExecCommand(ctx, fmt.Sprintf("ls -la --time-style=long-iso %s 2>/dev/null || echo 'DIRECTORY_NOT_FOUND'", path))
	if err != nil {
		return nil, err
	}

	if strings.Contains(output, "DIRECTORY_NOT_FOUND") {
		return nil, fmt.Errorf("directory not found: %s", path)
	}

	var files []FileInfo
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "total") {
			continue
		}

		// Parse ls -la output
		fields := strings.Fields(line)
		if len(fields) < 8 {
			continue
		}

		name := strings.Join(fields[7:], " ")
		if name == "." || name == ".." {
			continue
		}

		isDir := strings.HasPrefix(fields[0], "d")
		var size int64
		fmt.Sscanf(fields[4], "%d", &size)

		filePath := path
		if !strings.HasSuffix(filePath, "/") {
			filePath += "/"
		}
		filePath += name

		files = append(files, FileInfo{
			Name:    name,
			Path:    filePath,
			IsDir:   isDir,
			Size:    size,
			ModTime: fields[5] + " " + fields[6],
		})
	}

	return files, nil
}

// ReadFile reads the content of a file
func (c *Client) ReadFile(ctx context.Context, path string) (string, error) {
	output, err := c.ExecCommand(ctx, fmt.Sprintf("cat '%s' 2>/dev/null || echo 'FILE_NOT_FOUND_ERROR'", path))
	if err != nil {
		return "", err
	}

	if strings.Contains(output, "FILE_NOT_FOUND_ERROR") {
		return "", fmt.Errorf("file not found: %s", path)
	}

	return output, nil
}

// WriteFile writes content to a file
func (c *Client) WriteFile(ctx context.Context, path string, content string) error {
	// Create parent directory if needed
	dir := path[:strings.LastIndex(path, "/")]
	c.ExecCommand(ctx, fmt.Sprintf("mkdir -p '%s'", dir))

	// Use base64 encoding to safely transfer content with special characters
	encoded := base64.StdEncoding.EncodeToString([]byte(content))

	// Decode and write in the container
	_, err := c.ExecCommand(ctx, fmt.Sprintf("echo '%s' | base64 -d > '%s'", encoded, path))
	return err
}

// GrepFiles searches for a pattern in files
func (c *Client) GrepFiles(ctx context.Context, pattern string, path string) (string, error) {
	if path == "" {
		path = AppDir
	}

	// Use grep with:
	// -r: recursive
	// -n: line numbers
	// -I: ignore binary files
	// --exclude-dir: skip node_modules and .next directories
	// Limit output to prevent huge responses with invalid UTF-8
	output, err := c.ExecCommand(ctx, fmt.Sprintf(
		"grep -rnI --exclude-dir=node_modules --exclude-dir=.next --include='*.ts' --include='*.tsx' --include='*.js' --include='*.jsx' --include='*.json' --include='*.css' --include='*.md' '%s' '%s' 2>/dev/null | head -50 || true",
		pattern, path,
	))
	if err != nil {
		return "", err
	}

	return output, nil
}

// SearchReplace performs a search and replace in a file
func (c *Client) SearchReplace(ctx context.Context, path string, oldStr string, newStr string, replaceAll bool) error {
	// Read current content
	content, err := c.ReadFile(ctx, path)
	if err != nil {
		return err
	}

	// Perform replacement
	n := 1
	if replaceAll {
		n = -1
	}
	newContent := strings.Replace(content, oldStr, newStr, n)
	if newContent == content {
		return fmt.Errorf("pattern not found in file")
	}

	// Write back
	return c.WriteFile(ctx, path, newContent)
}
