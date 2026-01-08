import { useState, useEffect, useCallback } from 'react';
import { Folder, File, ChevronRight, ChevronDown, RefreshCw } from 'lucide-react';

interface FileInfo {
  name: string;
  path: string;
  is_dir: boolean;
  size: number;
  mod_time: string;
}

interface FileTreeProps {
  onFileSelect: (path: string) => void;
  selectedFile: string | null;
}

interface TreeNode extends FileInfo {
  children?: TreeNode[];
  isExpanded?: boolean;
  isLoading?: boolean;
}

export function FileTree({ onFileSelect, selectedFile }: FileTreeProps) {
  const [tree, setTree] = useState<TreeNode[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const fetchFiles = useCallback(async (path: string): Promise<FileInfo[]> => {
    const response = await fetch(`/api/files?path=${encodeURIComponent(path)}`);
    if (!response.ok) {
      throw new Error('Failed to fetch files');
    }
    return response.json();
  }, []);

  const loadRoot = useCallback(async () => {
    setIsLoading(true);
    setError(null);
    try {
      const files = await fetchFiles('/app');
      setTree(files.map(f => ({ ...f, isExpanded: false })));
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load files');
    } finally {
      setIsLoading(false);
    }
  }, [fetchFiles]);

  useEffect(() => {
    loadRoot();
  }, [loadRoot]);

  const toggleDirectory = async (node: TreeNode, path: number[]) => {
    const updateTree = (nodes: TreeNode[], indices: number[]): TreeNode[] => {
      if (indices.length === 0) return nodes;
      
      const [current, ...rest] = indices;
      return nodes.map((n, i) => {
        if (i !== current) return n;
        
        if (rest.length === 0) {
          return { ...n, isExpanded: !n.isExpanded };
        }
        
        return {
          ...n,
          children: n.children ? updateTree(n.children, rest) : n.children,
        };
      });
    };

    if (!node.isExpanded && !node.children) {
      // Load children
      const setLoading = (nodes: TreeNode[], indices: number[], loading: boolean): TreeNode[] => {
        if (indices.length === 0) return nodes;
        const [current, ...rest] = indices;
        return nodes.map((n, i) => {
          if (i !== current) return n;
          if (rest.length === 0) return { ...n, isLoading: loading };
          return {
            ...n,
            children: n.children ? setLoading(n.children, rest, loading) : n.children,
          };
        });
      };

      setTree(prev => setLoading(prev, path, true));
      
      try {
        const children = await fetchFiles(node.path);
        const setChildren = (nodes: TreeNode[], indices: number[], newChildren: FileInfo[]): TreeNode[] => {
          if (indices.length === 0) return nodes;
          const [current, ...rest] = indices;
          return nodes.map((n, i) => {
            if (i !== current) return n;
            if (rest.length === 0) {
              return {
                ...n,
                isLoading: false,
                isExpanded: true,
                children: newChildren.map(c => ({ ...c, isExpanded: false })),
              };
            }
            return {
              ...n,
              children: n.children ? setChildren(n.children, rest, newChildren) : n.children,
            };
          });
        };
        setTree(prev => setChildren(prev, path, children));
      } catch {
        setTree(prev => setLoading(prev, path, false));
      }
    } else {
      setTree(prev => updateTree(prev, path));
    }
  };

  const renderNode = (node: TreeNode, path: number[], depth: number) => {
    const isSelected = selectedFile === node.path;
    
    return (
      <div key={node.path}>
        <div
          className={`file-tree-item ${isSelected ? 'bg-[var(--accent-subtle)] text-[var(--accent)]' : ''}`}
          style={{ paddingLeft: `${8 + depth * 12}px` }}
          onClick={() => {
            if (node.is_dir) {
              toggleDirectory(node, path);
            } else {
              onFileSelect(node.path);
            }
          }}
        >
          {node.is_dir ? (
            <>
              {node.isLoading ? (
                <RefreshCw className="w-3 h-3 animate-spin text-[var(--text-muted)]" />
              ) : node.isExpanded ? (
                <ChevronDown className="w-3 h-3 text-[var(--text-muted)]" />
              ) : (
                <ChevronRight className="w-3 h-3 text-[var(--text-muted)]" />
              )}
              <Folder className="w-3 h-3 text-[var(--warning)]" />
            </>
          ) : (
            <>
              <span className="w-3" />
              <File className="w-3 h-3 text-[var(--text-muted)]" />
            </>
          )}
          <span className="truncate mono">{node.name}</span>
        </div>
        
        {node.is_dir && node.isExpanded && node.children && (
          <div>
            {node.children.map((child, i) => renderNode(child, [...path, i], depth + 1))}
          </div>
        )}
      </div>
    );
  };

  return (
    <div className="h-full flex flex-col">
      <div className="flex items-center justify-between px-3 py-2 border-b border-[var(--border-subtle)]">
        <h2 className="section-header">
          files
        </h2>
        <button
          onClick={loadRoot}
          disabled={isLoading}
          className="p-0.5 hover:bg-[var(--bg-tertiary)] rounded transition-colors"
        >
          <RefreshCw className={`w-3 h-3 text-[var(--text-muted)] ${isLoading ? 'animate-spin' : ''}`} />
        </button>
      </div>
      
      <div className="flex-1 overflow-auto py-1">
        {error ? (
          <div className="px-3 py-2 text-[var(--error)] text-[10px]">{error}</div>
        ) : tree.length === 0 && !isLoading ? (
          <div className="px-3 py-2 text-[var(--text-muted)] text-[10px]">
            no files yet. start container first.
          </div>
        ) : (
          tree.map((node, i) => renderNode(node, [i], 0))
        )}
      </div>
    </div>
  );
}
