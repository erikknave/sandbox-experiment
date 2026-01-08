import { useEffect, useRef, useState, useCallback } from 'react';

export interface ChatMessage {
  role: 'user' | 'assistant';
  content: string;
}

export interface ToolCall {
  name: string;
  args: Record<string, unknown>;
  result?: string;
}

export interface ChatResponse {
  type: string;
  content?: string;
  tool_calls?: ToolCall[];
  error?: string;
  done?: boolean;
}

interface UseWebSocketReturn {
  isConnected: boolean;
  sendMessage: (messages: ChatMessage[]) => void;
  responses: ChatResponse[];
  isLoading: boolean;
  clearResponses: () => void;
  stopGeneration: () => void;
}

export function useWebSocket(url: string): UseWebSocketReturn {
  const wsRef = useRef<WebSocket | null>(null);
  const [isConnected, setIsConnected] = useState(false);
  const [responses, setResponses] = useState<ChatResponse[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const reconnectTimeoutRef = useRef<number | null>(null);

  const connect = useCallback(() => {
    if (wsRef.current?.readyState === WebSocket.OPEN) return;

    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = () => {
      console.log('WebSocket connected');
      setIsConnected(true);
    };

    ws.onclose = () => {
      console.log('WebSocket disconnected');
      setIsConnected(false);
      setIsLoading(false);

      // Attempt to reconnect after 3 seconds
      reconnectTimeoutRef.current = window.setTimeout(() => {
        connect();
      }, 3000);
    };

    ws.onerror = (error) => {
      console.error('WebSocket error:', error);
    };

    ws.onmessage = (event) => {
      try {
        const data: ChatResponse = JSON.parse(event.data);
        
        if (data.type === 'response') {
          setResponses((prev) => [...prev, data]);
          
          if (data.done) {
            setIsLoading(false);
          }
        } else if (data.type === 'error') {
          setResponses((prev) => [...prev, data]);
          setIsLoading(false);
        }
      } catch (error) {
        console.error('Failed to parse WebSocket message:', error);
      }
    };
  }, [url]);

  useEffect(() => {
    connect();

    return () => {
      if (reconnectTimeoutRef.current) {
        clearTimeout(reconnectTimeoutRef.current);
      }
      if (wsRef.current) {
        wsRef.current.close();
      }
    };
  }, [connect]);

  const sendMessage = useCallback((messages: ChatMessage[]) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      setIsLoading(true);
      setResponses([]);
      wsRef.current.send(JSON.stringify({
        type: 'chat',
        messages,
      }));
    }
  }, []);

  const clearResponses = useCallback(() => {
    setResponses([]);
  }, []);

  const stopGeneration = useCallback(() => {
    setIsLoading(false);
    // Close and reconnect to cancel any pending requests
    if (wsRef.current) {
      wsRef.current.close();
    }
  }, []);

  return {
    isConnected,
    sendMessage,
    responses,
    isLoading,
    clearResponses,
    stopGeneration,
  };
}
