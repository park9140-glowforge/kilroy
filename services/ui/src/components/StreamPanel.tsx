import { useEffect, useState } from 'react';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export default function StreamPanel({ runId }: { runId?: string }) {
  const [logs, setLogs] = useState<string[]>([]);

  useEffect(() => {
    if (!runId) return;

    const es = new EventSource(`${API_URL}/api/stream/${runId}`, { withCredentials: true });
    es.onmessage = (event) => {
      setLogs((prev) => [...prev, event.data]);
    };

    return () => {
      es.close();
    };
  }, [runId]);

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-900 text-green-400 font-mono h-full min-h-[300px] overflow-y-auto">
      <h2 className="text-xl font-bold mb-4 text-white sticky top-0 bg-gray-900 py-2 border-b border-gray-800">Live Output</h2>
      {runId ? (
        <div className="space-y-1">
          {logs.map((log, i) => (
            <div key={i} className="break-all">{log}</div>
          ))}
        </div>
      ) : (
        <div className="text-gray-500 italic">No active run selected. waiting for stream...</div>
      )}
    </div>
  );
}
