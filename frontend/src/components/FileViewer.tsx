import { useState, useEffect, useCallback } from 'react';
import Editor from '@monaco-editor/react';
import { Save, X, FileCode } from 'lucide-react';

interface FileViewerProps {
  filePath: string | null;
  onClose: () => void;
}

export function FileViewer({ filePath, onClose }: FileViewerProps) {
  const [content, setContent] = useState<string>('');
  const [originalContent, setOriginalContent] = useState<string>('');
  const [isLoading, setIsLoading] = useState(false);
  const [isSaving, setIsSaving] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const loadFile = useCallback(async () => {
    if (!filePath) return;
    
    setIsLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`/api/files/content?path=${encodeURIComponent(filePath)}`);
      if (!response.ok) throw new Error('Failed to load file');
      const data = await response.json();
      setContent(data.content);
      setOriginalContent(data.content);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load file');
    } finally {
      setIsLoading(false);
    }
  }, [filePath]);

  useEffect(() => {
    loadFile();
  }, [loadFile]);

  const saveFile = async () => {
    if (!filePath) return;
    
    setIsSaving(true);
    setError(null);
    
    try {
      const response = await fetch('/api/files/content', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ path: filePath, content }),
      });
      
      if (!response.ok) throw new Error('Failed to save file');
      setOriginalContent(content);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save file');
    } finally {
      setIsSaving(false);
    }
  };

  const hasChanges = content !== originalContent;

  const getLanguage = (path: string): string => {
    const ext = path.split('.').pop()?.toLowerCase();
    const languageMap: Record<string, string> = {
      ts: 'typescript',
      tsx: 'typescript',
      js: 'javascript',
      jsx: 'javascript',
      json: 'json',
      css: 'css',
      scss: 'scss',
      html: 'html',
      md: 'markdown',
      yaml: 'yaml',
      yml: 'yaml',
    };
    return languageMap[ext || ''] || 'plaintext';
  };

  if (!filePath) {
    return (
      <div className="h-full flex items-center justify-center text-[var(--text-muted)]">
        <div className="text-center">
          <FileCode className="w-8 h-8 mx-auto mb-3 opacity-30" />
          <p className="text-[10px]">select a file to view</p>
        </div>
      </div>
    );
  }

  return (
    <div className="h-full flex flex-col">
      <div className="flex items-center justify-between px-3 py-1.5 border-b border-[var(--border-subtle)] bg-[var(--bg-tertiary)]">
        <div className="flex items-center gap-1.5 min-w-0">
          <FileCode className="w-3 h-3 text-[var(--accent)] flex-shrink-0" />
          <span className="text-[10px] truncate mono text-[var(--text-secondary)]" title={filePath}>
            {filePath.split('/').pop()}
          </span>
          {hasChanges && (
            <span className="w-1.5 h-1.5 rounded-full bg-[var(--warning)] flex-shrink-0" />
          )}
        </div>
        
        <div className="flex items-center gap-1">
          <button
            onClick={saveFile}
            disabled={!hasChanges || isSaving}
            className={`btn btn-primary text-[9px] py-0.5 px-2 flex items-center gap-1 ${
              !hasChanges ? 'opacity-30 cursor-not-allowed' : ''
            }`}
          >
            <Save className="w-2.5 h-2.5" />
            {isSaving ? 'saving...' : 'save'}
          </button>
          <button
            onClick={onClose}
            className="p-0.5 hover:bg-[var(--border-color)] rounded transition-colors"
          >
            <X className="w-3 h-3 text-[var(--text-muted)]" />
          </button>
        </div>
      </div>
      
      <div className="flex-1 overflow-hidden">
        {error ? (
          <div className="p-3 text-[var(--error)] text-[10px]">{error}</div>
        ) : isLoading ? (
          <div className="p-3 text-[var(--text-muted)] text-[10px]">loading...</div>
        ) : (
          <Editor
            height="100%"
            language={getLanguage(filePath)}
            value={content}
            onChange={(value) => setContent(value || '')}
            theme="vs-dark"
            options={{
              minimap: { enabled: false },
              fontSize: 11,
              fontFamily: "'IBM Plex Mono', 'SF Mono', 'Fira Code', monospace",
              lineNumbers: 'on',
              scrollBeyondLastLine: false,
              wordWrap: 'on',
              padding: { top: 8 },
              lineHeight: 18,
              renderLineHighlight: 'none',
              overviewRulerBorder: false,
              hideCursorInOverviewRuler: true,
              scrollbar: {
                verticalScrollbarSize: 6,
                horizontalScrollbarSize: 6,
              },
            }}
          />
        )}
      </div>
    </div>
  );
}
