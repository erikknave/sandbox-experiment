import { useState, useRef, useEffect } from 'react';
import { Send, Bot, User, Wrench, ChevronDown, ChevronRight, Square } from 'lucide-react';
import { useWebSocket } from '../hooks/useWebSocket';
import type { ChatMessage, ToolCall } from '../hooks/useWebSocket';

export function Chat() {
  const [input, setInput] = useState('');
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [expandedTools, setExpandedTools] = useState<Set<number>>(new Set());
  const messagesEndRef = useRef<HTMLDivElement>(null);
  
  const wsUrl = `ws://${window.location.hostname}:8080/api/chat`;
  const { isConnected, sendMessage, responses, isLoading, clearResponses, stopGeneration } = useWebSocket(wsUrl);

  const scrollToBottom = () => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  };

  useEffect(() => {
    scrollToBottom();
  }, [messages, responses]);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!input.trim() || isLoading || !isConnected) return;

    const newMessage: ChatMessage = { role: 'user', content: input.trim() };
    const updatedMessages = [...messages, newMessage];
    setMessages(updatedMessages);
    setInput('');
    clearResponses();
    sendMessage(updatedMessages);
  };

  // When we get a final response, add it to messages and clear responses
  useEffect(() => {
    const doneResponse = responses.find(r => r.done && r.content);
    if (doneResponse && doneResponse.content) {
      setMessages(prev => [...prev, { role: 'assistant', content: doneResponse.content! }]);
      clearResponses(); // Clear to prevent infinite loop
    }
  }, [responses, clearResponses]);

  const toggleTool = (index: number) => {
    setExpandedTools(prev => {
      const next = new Set(prev);
      if (next.has(index)) {
        next.delete(index);
      } else {
        next.add(index);
      }
      return next;
    });
  };

  const renderToolCall = (tool: ToolCall, index: number) => {
    const isExpanded = expandedTools.has(index);
    
    return (
      <div key={index} className="tool-call">
        <button
          onClick={() => toggleTool(index)}
          className="flex items-center gap-1.5 w-full text-left"
        >
          {isExpanded ? (
            <ChevronDown className="w-2.5 h-2.5 text-[var(--text-muted)]" />
          ) : (
            <ChevronRight className="w-2.5 h-2.5 text-[var(--text-muted)]" />
          )}
          <Wrench className="w-2.5 h-2.5 text-[var(--warning)]" />
          <span className="tool-call-name">{tool.name}</span>
        </button>
        
        {isExpanded && (
          <div className="mt-1.5 pl-4 text-[9px]">
            <div className="text-[var(--text-muted)] mb-1">args:</div>
            <pre className="bg-[var(--bg-secondary)] p-2 rounded text-[var(--text-secondary)] overflow-x-auto mono">
              {JSON.stringify(tool.args, null, 2)}
            </pre>
            {tool.result && (
              <>
                <div className="text-[var(--text-muted)] mt-1.5 mb-1">result:</div>
                <pre className="bg-[var(--bg-secondary)] p-2 rounded text-[var(--text-secondary)] overflow-x-auto max-h-32 mono">
                  {tool.result.length > 500 ? tool.result.slice(0, 500) + '...' : tool.result}
                </pre>
              </>
            )}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="h-full flex flex-col">
      <div className="flex items-center justify-between px-3 py-2 border-b border-[var(--border-subtle)]">
        <h2 className="section-header">
          chat
        </h2>
        <div className="flex items-center gap-1.5">
          <span className={`status-indicator ${isConnected ? 'running' : 'stopped'}`} />
          <span className="text-[9px] text-[var(--text-muted)] mono">
            {isConnected ? 'connected' : 'disconnected'}
          </span>
        </div>
      </div>
      
      <div className="flex-1 overflow-auto p-3 space-y-3">
        {messages.length === 0 && (
          <div className="text-center text-[var(--text-muted)] py-6">
            <Bot className="w-8 h-8 mx-auto mb-3 opacity-30" />
            <p className="text-[10px]">ask me to help with your next.js project</p>
            <p className="text-[9px] mt-1 opacity-60">
              i can read, write, and search files in the sandbox
            </p>
          </div>
        )}
        
        {messages.map((msg, i) => (
          <div
            key={i}
            className={`chat-message ${msg.role}`}
          >
            <div className="flex items-start gap-2">
              {msg.role === 'user' ? (
                <User className="w-3 h-3 mt-0.5 flex-shrink-0 opacity-70" />
              ) : (
                <Bot className="w-3 h-3 mt-0.5 flex-shrink-0 opacity-70" />
              )}
              <div className="flex-1 whitespace-pre-wrap">
                {msg.content}
              </div>
            </div>
          </div>
        ))}
        
        {/* Streaming responses - show what's happening */}
        {isLoading && responses.length > 0 && (
          <div className="space-y-1.5">
            {responses.map((resp, i) => (
              <div key={i}>
                {/* Show status messages (Running: ...) prominently */}
                {resp.content && !resp.done && (
                  <div className="flex items-center gap-1.5 px-2 py-1.5 bg-[var(--bg-tertiary)] rounded border border-[var(--border-subtle)]">
                    <div className="w-1.5 h-1.5 rounded-full bg-[var(--warning)] animate-pulse" />
                    <code className="text-[10px] text-[var(--text-secondary)] mono">
                      {resp.content}
                    </code>
                  </div>
                )}
                {/* Expandable tool details */}
                {resp.tool_calls?.map((tool, j) => renderToolCall(tool, i * 100 + j))}
              </div>
            ))}
          </div>
        )}
        
        {/* Show thinking only when no status updates yet */}
        {isLoading && responses.length === 0 && (
          <div className="flex items-center gap-1.5 text-[var(--text-muted)] text-[10px]">
            <div className="w-1.5 h-1.5 rounded-full bg-[var(--accent)] animate-pulse" />
            <span className="mono">thinking...</span>
          </div>
        )}
        
        <div ref={messagesEndRef} />
      </div>
      
      <form onSubmit={handleSubmit} className="p-3 border-t border-[var(--border-subtle)]">
        <div className="flex gap-1.5">
          <input
            type="text"
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder={isConnected ? "ask anything..." : "connecting..."}
            disabled={!isConnected || isLoading}
            className="flex-1 px-3 py-1.5 bg-[var(--bg-tertiary)] border border-[var(--border-color)] rounded text-[11px] focus:outline-none focus:border-[var(--accent)] disabled:opacity-40 placeholder:text-[var(--text-muted)]"
          />
          {isLoading ? (
            <button
              type="button"
              onClick={stopGeneration}
              className="btn btn-danger flex items-center gap-1"
            >
              <Square className="w-3 h-3" />
              stop
            </button>
          ) : (
            <button
              type="submit"
              disabled={!input.trim() || !isConnected}
              className="btn btn-primary flex items-center gap-1 disabled:opacity-30"
            >
              <Send className="w-3 h-3" />
            </button>
          )}
        </div>
      </form>
    </div>
  );
}
