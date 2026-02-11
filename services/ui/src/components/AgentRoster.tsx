import { useEffect, useState } from 'react';

interface Agent {
  id: string;
  name: string;
  status: string;
}

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

const statusStyles: Record<string, string> = {
  idle: 'bg-green-900 text-green-300 border-green-700',
  busy: 'bg-yellow-900 text-yellow-300 border-yellow-700',
  error: 'bg-red-900 text-red-300 border-red-700',
  offline: 'bg-gray-900 text-gray-400 border-gray-600',
};

function statusBadge(status: string) {
  const key = status.toLowerCase();
  const style = statusStyles[key] ?? 'bg-gray-900 text-gray-400 border-gray-600';
  return (
    <span className={`text-xs px-2 py-1 rounded border ${style}`}>
      {status}
    </span>
  );
}

export default function AgentRoster() {
  const [agents, setAgents] = useState<Agent[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchAgents() {
      try {
        const res = await fetch(`${API_URL}/api/agents`, { credentials: 'include' });
        if (!res.ok) {
          throw new Error(`Failed to fetch agents: ${res.status}`);
        }
        const data: Agent[] = await res.json();
        if (!cancelled) {
          setAgents(data);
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

    fetchAgents();

    const interval = setInterval(() => {
      void fetchAgents();
    }, 10_000);

    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, []);

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-800">
      <h2 className="text-xl font-bold mb-4">Agents</h2>
      {loading ? (
        <div className="text-gray-400 text-center py-4">Loading agents...</div>
      ) : error ? (
        <div className="text-red-400 text-center py-4">{error}</div>
      ) : agents.length === 0 ? (
        <div className="text-gray-400 text-center py-4">No agents registered.</div>
      ) : (
        <ul className="space-y-2">
          {agents.map((agent) => (
            <li key={agent.id} className="flex items-center justify-between p-2 bg-gray-700 rounded">
              <span>{agent.name || agent.id}</span>
              {statusBadge(agent.status)}
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
