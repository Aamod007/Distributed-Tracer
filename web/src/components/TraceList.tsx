interface Trace {
  trace_id: string
  service: string
  operation: string
  status: 'ok' | 'error'
  duration: number
  timestamp: string
  spans: number
}

const mockTraces: Trace[] = [
  { trace_id: '4bf92f3577b34da6a3ce929d0e0e4736', service: 'gateway', operation: 'CreateOrder', status: 'ok', duration: 145, timestamp: '2026-05-21T10:00:00Z', spans: 8 },
  { trace_id: 'a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6', service: 'gateway', operation: 'CreateOrder', status: 'error', duration: 2340, timestamp: '2026-05-21T10:00:05Z', spans: 6 },
  { trace_id: 'f6e5d4c3b2a1f0e9d8c7b6a5f4e3d2c1', service: 'gateway', operation: 'GetOrder', status: 'ok', duration: 52, timestamp: '2026-05-21T10:00:10Z', spans: 4 },
  { trace_id: '1234567890abcdef1234567890abcdef', service: 'gateway', operation: 'CreateOrder', status: 'ok', duration: 178, timestamp: '2026-05-21T10:00:15Z', spans: 10 },
  { trace_id: 'abcdef1234567890abcdef1234567890', service: 'gateway', operation: 'CreateOrder', status: 'error', duration: 5020, timestamp: '2026-05-21T10:00:20Z', spans: 5 },
]

interface TraceListProps {
  onSelectTrace: (trace: Trace) => void
}

export default function TraceList({ onSelectTrace }: TraceListProps) {
  return (
    <table>
      <thead>
        <tr>
          <th>Trace ID</th>
          <th>Service</th>
          <th>Operation</th>
          <th>Status</th>
          <th>Duration</th>
          <th>Spans</th>
        </tr>
      </thead>
      <tbody>
        {mockTraces.map(trace => (
          <tr
            key={trace.trace_id}
            onClick={() => onSelectTrace(trace)}
            style={{ cursor: 'pointer' }}
          >
            <td style={{ fontFamily: 'monospace', fontSize: '0.75rem' }}>
              {trace.trace_id.slice(0, 16)}...
            </td>
            <td>{trace.service}</td>
            <td>{trace.operation}</td>
            <td className={trace.status === 'ok' ? 'status-ok' : 'status-error'}>
              {trace.status}
            </td>
            <td>{trace.duration}ms</td>
            <td>{trace.spans}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
