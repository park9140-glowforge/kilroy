import { useEffect, useState } from 'react';

interface Message {
  id: string;
  from: string;
  to: string;
  body: string;
  timestamp: string;
}

const API_URL = import.meta.env.VITE_API_URL ?? 'http://localhost:8080';

function formatTime(ts: string): string {
  try {
    return new Date(ts).toLocaleTimeString();
  } catch {
    return ts;
  }
}

export default function MessageInbox() {
  const [messages, setMessages] = useState<Message[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    async function fetchMessages() {
      try {
        const res = await fetch(`${API_URL}/api/messages`, { credentials: 'include' });
        if (!res.ok) {
          throw new Error(`Failed to fetch messages: ${res.status}`);
        }
        const data: Message[] = await res.json();
        if (!cancelled) {
          setMessages(data);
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

    fetchMessages();

    const interval = setInterval(() => {
      void fetchMessages();
    }, 5_000);

    return () => {
      cancelled = true;
      clearInterval(interval);
    };
  }, []);

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-800">
      <h2 className="text-xl font-bold mb-4">Messages</h2>
      {loading ? (
        <div className="text-gray-400 text-center py-4">Loading messages...</div>
      ) : error ? (
        <div className="text-red-400 text-center py-4">{error}</div>
      ) : messages.length === 0 ? (
        <div className="text-gray-400 text-center py-4">No new messages.</div>
      ) : (
        <ul className="space-y-2 max-h-64 overflow-y-auto">
          {messages.map((msg) => (
            <li key={msg.id} className="p-2 bg-gray-700 rounded">
              <div className="flex items-center justify-between text-xs text-gray-400 mb-1">
                <span>
                  <span className="text-blue-400">{msg.from}</span>
                  {' -> '}
                  <span className="text-purple-400">{msg.to}</span>
                </span>
                <span>{formatTime(msg.timestamp)}</span>
              </div>
              <div className="text-sm text-gray-200 break-words">{msg.body}</div>
            </li>
          ))}
        </ul>
      )}
    </div>
  );
}
