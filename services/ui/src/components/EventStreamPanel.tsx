import { useEffect, useState } from 'react';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

type EventItem = {
  id: string;
  type: string;
  timestamp: string;
  message?: string;
  agent_id?: string;
  from_agent_id?: string;
  to_agent_id?: string;
  message_id?: string;
  run_id?: string;
  work_item_id?: string;
  node_id?: string;
  email_from?: string;
  email_to?: string;
  subject?: string;
  status?: string;
  model?: string;
};

const formatTime = (iso?: string) => {
  if (!iso) return '';
  const date = new Date(iso);
  return date.toLocaleTimeString();
};

const formatDetails = (evt: EventItem) => {
  const parts: string[] = [];
  if (evt.agent_id) parts.push(`agent=${evt.agent_id}`);
  if (evt.from_agent_id) parts.push(`from=${evt.from_agent_id}`);
  if (evt.to_agent_id) parts.push(`to=${evt.to_agent_id}`);
  if (evt.work_item_id) parts.push(`work=${evt.work_item_id}`);
  if (evt.node_id) parts.push(`node=${evt.node_id}`);
  if (evt.run_id) parts.push(`run=${evt.run_id}`);
  if (evt.model) parts.push(`model=${evt.model}`);
  if (evt.status) parts.push(`status=${evt.status}`);
  if (evt.email_from) parts.push(`email_from=${evt.email_from}`);
  if (evt.email_to) parts.push(`email_to=${evt.email_to}`);
  if (evt.subject) parts.push(`subject=${evt.subject}`);
  return parts.join(' ');
};

export default function EventStreamPanel() {
  const [events, setEvents] = useState<EventItem[]>([]);

  useEffect(() => {
    const es = new EventSource(`${API_URL}/api/events/stream`, { withCredentials: true });
    es.onmessage = (event) => {
      try {
        const parsed = JSON.parse(event.data) as EventItem;
        setEvents((prev) => [...prev, parsed]);
      } catch (err) {
        setEvents((prev) => [
          ...prev,
          {
            id: `parse-${Date.now()}`,
            type: 'event_stream_parse_error',
            timestamp: new Date().toISOString(),
            message: event.data,
          },
        ]);
      }
    };

    return () => {
      es.close();
    };
  }, []);

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-900 text-green-300 font-mono h-full min-h-[400px] overflow-y-auto">
      <h2 className="text-xl font-bold mb-4 text-white sticky top-0 bg-gray-900 py-2 border-b border-gray-800">
        Global Event Stream
      </h2>
      {events.length === 0 ? (
        <div className="text-gray-500 italic">Waiting for events...</div>
      ) : (
        <div className="space-y-2">
          {events.map((evt) => (
            <div key={evt.id} className="break-words">
              <div className="text-xs text-gray-500">
                [{formatTime(evt.timestamp)}] {evt.type}
              </div>
              {formatDetails(evt) && <div className="text-xs text-gray-400">{formatDetails(evt)}</div>}
              {evt.message && <div className="text-green-200">{evt.message}</div>}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
