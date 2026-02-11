import { useState } from 'react';
import RequestForm from './components/RequestForm';
import AgentRoster from './components/AgentRoster';
import MessageInbox from './components/MessageInbox';
import CXDBViewer from './components/CXDBViewer';
import EventStreamPanel from './components/EventStreamPanel';
import PipelineApp from './components/pipelines/PipelineApp';

type AppMode = 'agents' | 'pipelines';

function App() {
  const [mode, setMode] = useState<AppMode>('agents');

  // If in pipeline mode, render the pipeline app
  if (mode === 'pipelines') {
    return (
      <>
        <div className="fixed top-4 right-4 z-50">
          <button
            onClick={() => setMode('agents')}
            className="px-4 py-2 bg-gray-800 hover:bg-gray-700 text-white rounded-lg border border-gray-700 transition-colors shadow-lg"
          >
            ← Switch to Agent UI
          </button>
        </div>
        <PipelineApp />
      </>
    );
  }

  // Default agent orchestration UI
  return (
    <div className="min-h-screen bg-gray-900 text-gray-100 p-8 font-sans">
      <header className="mb-8 border-b border-gray-700 pb-4">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold bg-gradient-to-r from-blue-400 to-purple-500 bg-clip-text text-transparent">
              GF Software Factory
            </h1>
            <p className="text-gray-400 mt-1">Autonomous Agent Orchestration</p>
          </div>
          <button
            onClick={() => setMode('pipelines')}
            className="px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg transition-colors"
          >
            Switch to Pipeline UI →
          </button>
        </div>
      </header>

      <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
        {/* Left Column: Agents & Messages */}
        <div className="lg:col-span-3 space-y-6">
          <AgentRoster />
          <MessageInbox />
        </div>

        {/* Middle Column: Request & Viewer */}
        <div className="lg:col-span-5 space-y-6">
          <RequestForm />
          <CXDBViewer />
        </div>

        {/* Right Column: Global Event Stream */}
        <div className="lg:col-span-4">
          <EventStreamPanel />
        </div>
      </div>
    </div>
  );
}

export default App;
