# Sandbox Agent MVP

A local development environment with a Vite frontend, Go backend running a Gemini agent, and a Docker container running a hot-reloading Next.js app.

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│              Vite Frontend (localhost:5173)              │
│  ┌──────────────┐ ┌──────────────┐ ┌─────────────────┐  │
│  │   File Tree  │ │ Editor/Chat  │ │   Preview       │  │
│  │   (sidebar)  │ │  (tabbed)    │ │   (iframe)      │  │
│  └──────────────┘ └──────────────┘ └─────────────────┘  │
└────────────────────────────┬────────────────────────────┘
                             │ REST + WebSocket
┌────────────────────────────▼────────────────────────────┐
│              Go Backend (localhost:8080)                 │
│  ┌──────────────┐ ┌──────────────┐ ┌─────────────────┐  │
│  │  Gemini API  │ │ Docker SDK   │ │   REST API      │  │
│  │  + Tools     │ │ (container)  │ │   + WebSocket   │  │
│  └──────────────┘ └──────────────┘ └─────────────────┘  │
└────────────────────────────┬────────────────────────────┘
                             │ Docker API
┌────────────────────────────▼────────────────────────────┐
│              Docker Container                            │
│  ┌──────────────────────────────────────────────────┐   │
│  │  Next.js App (localhost:3000)                    │   │
│  │  - Hot reload enabled                            │   │
│  │  - Files at /app/sandbox-app                     │   │
│  └──────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────┘
```

## Prerequisites

- Go 1.24+
- Node.js 20+
- Docker
- Gemini API key (get one at https://aistudio.google.com/)

## Setup

### 1. Set Environment Variables

Create a `.env` file in the `backend` directory:

```bash
cd backend
echo "GEMINI_API_KEY=your-api-key-here" > .env
```

### 2. Start the Go Backend

```bash
cd backend
go run cmd/server/main.go
```

The backend will start on http://localhost:8080

### 3. Start the Frontend

In a new terminal:

```bash
cd frontend
npm install  # if not done already
npm run dev
```

The frontend will start on http://localhost:5173

### 4. Start the Sandbox Container

1. Open http://localhost:5173 in your browser
2. Click "Start Container" in the toolbar
3. Wait for the Next.js app to initialize (~30-60 seconds)
4. The preview pane will show your Next.js app once ready

## Features

### File Browser
- Browse files in the sandbox container
- Click files to open in the editor
- Expandable directory tree

### Code Editor
- Monaco editor with syntax highlighting
- Edit and save files directly in the container
- Changes trigger Next.js hot reload

### Chat with Gemini Agent
- Natural language interface to modify your project
- Agent can:
  - Read and write files
  - Search with grep
  - Run shell commands
  - Make targeted edits with search/replace

### Live Preview
- Embedded iframe showing your Next.js app
- Auto-refreshes on file changes
- Can open in new tab or expand

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/files?path=...` | List directory |
| GET | `/api/files/content?path=...` | Read file |
| POST | `/api/files/content` | Write file |
| POST | `/api/files/grep` | Search files |
| POST | `/api/container/start` | Start container |
| POST | `/api/container/stop` | Stop container |
| GET | `/api/container/status` | Get status |
| DELETE | `/api/container` | Remove container |
| WS | `/api/chat` | Chat WebSocket |

## Agent Tools

The Gemini agent has access to these tools:

- `list_files(path)` - List directory contents
- `read_file(path)` - Read file content
- `write_file(path, content)` - Write/create file
- `search_replace(path, old, new)` - Edit file
- `grep_search(pattern, path)` - Search in files
- `run_command(command)` - Run shell command

## Example Prompts

Try asking the agent:

- "Show me the main page component"
- "Add a counter button to the home page"
- "Create a new component called Header with a navigation menu"
- "Search for all uses of useState in the project"
- "Install and set up a new npm package like framer-motion"

## Troubleshooting

### Container won't start
- Make sure Docker is running
- Check if port 3000 is available
- Look at backend logs for errors

### Preview not loading
- Container may still be initializing (check status)
- Try refreshing the iframe
- Open http://localhost:3000 directly

### Chat not connecting
- Ensure backend is running on port 8080
- Check browser console for WebSocket errors

### Changes not reflecting
- Next.js hot reload should auto-update
- Try manual refresh in preview
- Check if file save was successful

## Tech Stack

**Backend:**
- Go 1.24
- Chi router
- Docker SDK
- Gemini API (google/generative-ai-go)
- Gorilla WebSocket

**Frontend:**
- Vite
- React 18
- TypeScript
- Tailwind CSS
- Monaco Editor
- Lucide Icons
