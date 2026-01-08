import { useState } from 'react';
import { Play, Square, Trash2, PanelLeftClose, PanelLeft } from 'lucide-react';
import { FileTree } from './components/FileTree';
import { FileViewer } from './components/FileViewer';
import { Chat } from './components/Chat';
import { Preview } from './components/Preview';
import { useContainerStatus } from './hooks/useContainerStatus';

type ActiveTab = 'editor' | 'chat';

function App() {
  const [selectedFile, setSelectedFile] = useState<string | null>(null);
  const [activeTab, setActiveTab] = useState<ActiveTab>('chat');
  const [isFileTreeOpen, setIsFileTreeOpen] = useState(false);
  const { status, isLoading, start, stop } = useContainerStatus();

  const handleRemove = async () => {
    if (!confirm('Remove the container? This will delete all files in the sandbox.')) return;
    
    try {
      const response = await fetch('/api/container', { method: 'DELETE' });
      if (!response.ok) throw new Error('Failed to remove container');
    } catch (err) {
      console.error('Failed to remove container:', err);
    }
  };

  const getStatusText = () => {
    if (!status) return 'unknown';
    if (status.status === 'not_created') return 'idle';
    return status.status.toLowerCase();
  };

  const getStatusClass = () => {
    if (!status) return 'stopped';
    if (status.running) return 'running';
    if (status.status === 'starting' || isLoading) return 'starting';
    return 'stopped';
  };

  return (
    <div className="h-screen flex flex-col bg-[var(--bg-primary)]">
      {/* Toolbar */}
      <header className="flex items-center justify-between px-3 py-2 border-b border-[var(--border-subtle)] bg-[var(--bg-secondary)]">
        <div className="flex items-center gap-3">
          <button
            onClick={() => setIsFileTreeOpen(!isFileTreeOpen)}
            className="p-1 hover:bg-[var(--bg-tertiary)] rounded transition-colors"
            title={isFileTreeOpen ? "Hide files" : "Show files"}
          >
            {isFileTreeOpen ? (
              <PanelLeftClose className="w-3.5 h-3.5 text-[var(--text-secondary)]" />
            ) : (
              <PanelLeft className="w-3.5 h-3.5 text-[var(--text-secondary)]" />
            )}
          </button>
          
          <h1 className="text-xs font-medium tracking-wide">
            <span className="text-[var(--accent)] mono">sandbox</span>
            <span className="text-[var(--text-muted)] mx-1">/</span>
            <span className="text-[var(--text-secondary)]">agent</span>
          </h1>
          
          <div className="flex items-center gap-1.5 text-[10px]">
            <span className={`status-indicator ${getStatusClass()}`} />
            <span className="text-[var(--text-muted)] mono">{getStatusText()}</span>
          </div>
        </div>
        
        <div className="flex items-center gap-1.5">
          {!status?.running ? (
            <button
              onClick={start}
              disabled={isLoading}
              className="btn btn-primary flex items-center gap-1.5"
            >
              <Play className="w-3 h-3" />
              {isLoading ? 'starting...' : 'start'}
            </button>
          ) : (
            <button
              onClick={stop}
              disabled={isLoading}
              className="btn btn-secondary flex items-center gap-1.5"
            >
              <Square className="w-3 h-3" />
              stop
            </button>
          )}
          
          <button
            onClick={handleRemove}
            disabled={isLoading || status?.running}
            className="btn btn-danger flex items-center gap-1 disabled:opacity-30"
            title="Remove container"
          >
            <Trash2 className="w-3 h-3" />
          </button>
        </div>
      </header>

      {/* Main content */}
      <main className="flex-1 flex overflow-hidden">
        {/* File tree sidebar - collapsible */}
        <aside 
          className={`border-r border-[var(--border-subtle)] bg-[var(--bg-secondary)] flex-shrink-0 transition-all duration-200 ease-out overflow-hidden ${
            isFileTreeOpen ? 'w-52' : 'w-0'
          }`}
        >
          <div className="w-52 h-full">
            <FileTree
              onFileSelect={(path) => {
                setSelectedFile(path);
                setActiveTab('editor');
              }}
              selectedFile={selectedFile}
            />
          </div>
        </aside>

        {/* Center panel - Editor or Chat */}
        <div className="flex-1 flex flex-col min-w-0">
          {/* Tabs */}
          <div className="flex border-b border-[var(--border-subtle)] bg-[var(--bg-secondary)]">
            <button
              onClick={() => setActiveTab('editor')}
              className={`px-3 py-1.5 text-[10px] font-medium transition-colors ${
                activeTab === 'editor'
                  ? 'text-[var(--accent)] border-b border-[var(--accent)]'
                  : 'text-[var(--text-muted)] hover:text-[var(--text-secondary)]'
              }`}
            >
              editor
            </button>
            <button
              onClick={() => setActiveTab('chat')}
              className={`px-3 py-1.5 text-[10px] font-medium transition-colors ${
                activeTab === 'chat'
                  ? 'text-[var(--accent)] border-b border-[var(--accent)]'
                  : 'text-[var(--text-muted)] hover:text-[var(--text-secondary)]'
              }`}
            >
              chat
            </button>
          </div>

          {/* Tab content */}
          <div className="flex-1 overflow-hidden">
            {activeTab === 'editor' ? (
              <FileViewer
                filePath={selectedFile}
                onClose={() => {
                  setSelectedFile(null);
                  setActiveTab('chat');
                }}
              />
            ) : (
              <Chat />
            )}
          </div>
        </div>

        {/* Preview panel - takes ~50% width */}
        <aside className="w-1/2 border-l border-[var(--border-subtle)] bg-[var(--bg-secondary)] flex-shrink-0">
          <Preview isContainerRunning={status?.running || false} />
        </aside>
      </main>
    </div>
  );
}

export default App;
