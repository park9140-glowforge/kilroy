import { useEffect, useState } from 'react';

interface Turn {
  role: string;
  content: string;
  timestamp: string;
}

interface Context {
  id: string;
  agentId: string;
  turns: Turn[];
  createdAt: string;
}

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

function formatTime(ts: string): string {
  try {
    return new Date(ts).toLocaleString();
  } catch {
    return ts;
  }
}

export default function CXDBViewer() {
  const [contexts, setContexts] = useState<Context[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [expandedId, setExpandedId] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchContexts() {
      try {
        const res = await fetch(`${API_URL}/api/cxdb/contexts`, { credentials: 'include' });
        if (!res.ok) {
          throw new Error(`Failed to fetch contexts: ${res.status}`);
        }
        const data = await res.json();
        const list: Context[] = Array.isArray(data) ? data : (data.contexts ?? []);
        if (!cancelled) {
          setContexts(list);
          setError(null);
        }
      } catch (err) {
        if (!cancelled) {
          setError(err instanceof Error ? err.message : 'Unknown error');
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    fetchContexts();

    return () => {
      cancelled = true;
    };
  }, []);

  function toggleExpand(id: string) {
    setExpandedId((prev) => (prev === id ? null : id));
  }

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-800">
      <h2 className="text-xl font-bold mb-4">CXDB Viewer</h2>
      {loading ? (
        <div className="text-gray-400 text-center py-4">Loading interactions...</div>
      ) : error ? (
        <div className="text-red-400 text-center py-4">{error}</div>
      ) : contexts.length === 0 ? (
        <div className="text-gray-400 text-center py-4">No interactions recorded.</div>
      ) : (
        <ul className="space-y-2 max-h-96 overflow-y-auto">
          {contexts.map((ctx) => (
            <li key={ctx.id} className="bg-gray-700 rounded">
              <button
                type="button"
                onClick={() => toggleExpand(ctx.id)}
                className="w-full flex items-center justify-between p-2 text-left hover:bg-gray-600 rounded transition-colors"
              >
                <span className="text-sm font-medium text-gray-200">
                  {ctx.agentId}
                  <span className="ml-2 text-xs text-gray-400">
                    ({ctx.turns?.length ?? 0} turn{ctx.turns?.length === 1 ? '' : 's'})
                  </span>
                </span>
                <span className="text-xs text-gray-400">{formatTime(ctx.createdAt)}</span>
              </button>
              {expandedId === ctx.id && (
                <div className="border-t border-gray-600 p-2 space-y-2">
                  {ctx.turns && ctx.turns.length > 0 ? (
                    ctx.turns.map((turn, i) => (
                      <div key={i} className="text-sm">
                        <div className="flex items-center gap-2 mb-1">
                          <span className={`text-xs font-mono px-1 rounded ${
                            turn.role === 'user'
                              ? 'bg-blue-900 text-blue-300'
                              : 'bg-purple-900 text-purple-300'
                          }`}>
                            {turn.role}
                          </span>
                          <span className="text-xs text-gray-500">{formatTime(turn.timestamp)}</span>
                        </div>
                        <div className="text-gray-300 break-words whitespace-pre-wrap pl-2 border-l-2 border-gray-600">
                          {turn.content}
                        </div>
                      </div>
                    ))
                  ) : (
                    <div className="text-gray-400 text-sm">No turns in this context.</div>
                  )}
                </div>
              )}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
