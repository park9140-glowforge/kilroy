import React, { useState } from 'react';

const API_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080';

export default function RequestForm({ onRunCreated }: { onRunCreated?: (runId: string) => void }) {
  const [agentId, setAgentId] = useState('');
  const [prompt, setPrompt] = useState('');
  const [model, setModel] = useState('claude-sonnet-4-5');

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await fetch(`${API_URL}/api/requests`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ task: prompt, agentId, model }),
      });
      const data = await res.json();
      if (data.run_id && onRunCreated) {
        onRunCreated(data.run_id);
      }
    } catch (error) {
      console.error('Error submitting request:', error);
    }
  };

  return (
    <div className="p-4 border border-gray-700 rounded shadow-md bg-gray-800">
      <h2 className="text-xl font-bold mb-4">Request Work</h2>
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <div>
          <label className="block mb-1 text-sm text-gray-300">Agent ID</label>
          <input
            type="text"
            value={agentId}
            onChange={(e) => setAgentId(e.target.value)}
            className="w-full p-2 rounded bg-gray-700 border border-gray-600 focus:border-blue-500 focus:outline-none"
            required
          />
        </div>
        <div>
          <label className="block mb-1 text-sm text-gray-300">Task Prompt</label>
          <textarea
            value={prompt}
            onChange={(e) => setPrompt(e.target.value)}
            className="w-full p-2 rounded bg-gray-700 border border-gray-600 focus:border-blue-500 focus:outline-none h-24"
            required
          />
        </div>
        <div>
          <label className="block mb-1 text-sm text-gray-300">Model</label>
          <select
            value={model}
            onChange={(e) => setModel(e.target.value)}
            className="w-full p-2 rounded bg-gray-700 border border-gray-600 focus:border-blue-500 focus:outline-none"
          >
            <optgroup label="Claude">
              <option value="claude-opus-4-6">Claude Opus 4.6</option>
              <option value="claude-sonnet-4-5">Claude Sonnet 4.5</option>
            </optgroup>
            <optgroup label="Cursor">
              <option value="gpt-5.2">GPT 5.2</option>
              <option value="gpt-5.2-codex">GPT 5.2 Codex</option>
              <option value="gemini-3.0-pro">Gemini 3.0 Pro</option>
              <option value="gemini-3.0-flash">Gemini 3.0 Flash</option>
            </optgroup>
          </select>
        </div>
        <button type="submit" className="bg-blue-600 hover:bg-blue-500 text-white p-2 rounded font-medium transition-colors">
          Submit
        </button>
      </form>
    </div>
  );
}
