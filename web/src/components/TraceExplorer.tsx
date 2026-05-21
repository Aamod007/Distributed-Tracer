import { useState } from 'react'
import TraceList from './TraceList'
import WaterfallView from './WaterfallView'

interface Trace {
  trace_id: string
  service: string
  operation: string
  status: 'ok' | 'error'
  duration: number
  timestamp: string
  spans: number
}

export default function TraceExplorer() {
  const [selectedTrace, setSelectedTrace] = useState<Trace | null>(null)
  const [filter, setFilter] = useState({ service: '', status: '' })

  return (
    <div>
      <h2>Trace Explorer</h2>

      <div className="card" style={{ marginBottom: '1.5rem' }}>
        <div style={{ display: 'flex', gap: '1rem' }}>
          <div>
            <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>Service</label>
            <select
              value={filter.service}
              onChange={e => setFilter({ ...filter, service: e.target.value })}
              style={{ padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
            >
              <option value="">All</option>
              <option value="gateway">gateway</option>
              <option value="user">user</option>
              <option value="order">order</option>
              <option value="payment">payment</option>
            </select>
          </div>
          <div>
            <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>Status</label>
            <select
              value={filter.status}
              onChange={e => setFilter({ ...filter, status: e.target.value })}
              style={{ padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
            >
              <option value="">All</option>
              <option value="ok">OK</option>
              <option value="error">Error</option>
            </select>
          </div>
        </div>
      </div>

      <div className="grid" style={{ gridTemplateColumns: selectedTrace ? '1fr 1fr' : '1fr' }}>
        <div className="card">
          <h3>Traces</h3>
          <TraceList onSelectTrace={setSelectedTrace} />
        </div>

        {selectedTrace && (
          <div className="card">
            <h3>Waterfall View</h3>
            <WaterfallView traceId={selectedTrace.trace_id} />
          </div>
        )}
      </div>
    </div>
  )
}
