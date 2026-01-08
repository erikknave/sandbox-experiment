import { useState } from 'react';
import { RefreshCw, ExternalLink, Maximize2, Minimize2 } from 'lucide-react';

interface PreviewProps {
  isContainerRunning: boolean;
}

export function Preview({ isContainerRunning }: PreviewProps) {
  const [isExpanded, setIsExpanded] = useState(false);
  const [key, setKey] = useState(0);

  const previewUrl = 'http://localhost:3000';

  const refresh = () => {
    setKey(k => k + 1);
  };

  if (!isContainerRunning) {
    return (
      <div className="h-full flex items-center justify-center text-[var(--text-muted)]">
        <div className="text-center">
          <div className="w-8 h-8 mx-auto mb-3 rounded bg-[var(--bg-tertiary)] flex items-center justify-center">
            <span className="text-sm">◇</span>
          </div>
          <p className="text-[10px]">start container to preview</p>
          <p className="text-[9px] mt-1 opacity-50 mono">
            localhost:3000
          </p>
        </div>
      </div>
    );
  }

  return (
    <div className={`h-full flex flex-col ${isExpanded ? 'fixed inset-0 z-50 bg-[var(--bg-primary)]' : ''}`}>
      <div className="flex items-center justify-between px-3 py-1.5 border-b border-[var(--border-subtle)] bg-[var(--bg-tertiary)]">
        <div className="flex items-center gap-2">
          <span className="section-header">preview</span>
          <span className="text-[9px] text-[var(--text-muted)] mono">:3000</span>
        </div>
        
        <div className="flex items-center gap-0.5">
          <button
            onClick={refresh}
            className="p-1 hover:bg-[var(--border-color)] rounded transition-colors"
            title="Refresh"
          >
            <RefreshCw className="w-3 h-3 text-[var(--text-muted)]" />
          </button>
          <a
            href={previewUrl}
            target="_blank"
            rel="noopener noreferrer"
            className="p-1 hover:bg-[var(--border-color)] rounded transition-colors"
            title="Open in new tab"
          >
            <ExternalLink className="w-3 h-3 text-[var(--text-muted)]" />
          </a>
          <button
            onClick={() => setIsExpanded(!isExpanded)}
            className="p-1 hover:bg-[var(--border-color)] rounded transition-colors"
            title={isExpanded ? "Minimize" : "Maximize"}
          >
            {isExpanded ? (
              <Minimize2 className="w-3 h-3 text-[var(--text-muted)]" />
            ) : (
              <Maximize2 className="w-3 h-3 text-[var(--text-muted)]" />
            )}
          </button>
        </div>
      </div>
      
      <div className="flex-1 bg-white">
        <iframe
          key={key}
          src={previewUrl}
          className="w-full h-full border-0"
          title="Next.js Preview"
          sandbox="allow-scripts allow-same-origin allow-forms allow-popups"
        />
      </div>
    </div>
  );
}
