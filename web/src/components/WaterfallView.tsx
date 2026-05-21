interface Span {
  name: string
  service: string
  start: number
  duration: number
  status: 'ok' | 'error'
  attributes: Record<string, string>
  events: string[]
}

interface WaterfallViewProps {
  traceId: string
}

const mockSpans: Span[] = [
  { name: 'Gateway.CreateOrder', service: 'gateway', start: 0, duration: 145, status: 'ok', attributes: { 'user_id': 'u1', 'item': 'widget' }, events: ['user_validated', 'order_created'] },
  { name: 'UserService.GetUser', service: 'user', start: 5, duration: 25, status: 'ok', attributes: { 'user_id': 'u1' }, events: ['user_found'] },
  { name: 'OrderService.CreateOrder', service: 'order', start: 35, duration: 105, status: 'ok', attributes: { 'order_id': 'ord_123' }, events: ['order_created', 'payment_processing', 'payment_completed'] },
  { name: 'PaymentService.Charge', service: 'payment', start: 50, duration: 80, status: 'ok', attributes: { 'transaction_id': 'tx_456' }, events: ['payment_initiated', 'payment_completed'] },
]

export default function WaterfallView({ traceId }: WaterfallViewProps) {
  const maxDuration = Math.max(...mockSpans.map(s => s.start + s.duration))

  return (
    <div>
      <h4 style={{ marginBottom: '1rem', fontFamily: 'monospace' }}>Trace: {traceId}</h4>
      {mockSpans.map((span, i) => {
        const left = (span.start / maxDuration) * 100
        const width = (span.duration / maxDuration) * 100
        return (
          <div key={i} style={{ marginBottom: '0.5rem' }}>
            <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: '0.25rem' }}>
              <span style={{ fontSize: '0.875rem' }}>
                <span style={{ color: '#94a3b8' }}>[{span.service}]</span> {span.name}
              </span>
              <span style={{ fontSize: '0.75rem', color: '#94a3b8' }}>{span.duration}ms</span>
            </div>
            <div style={{ position: 'relative', height: '24px', background: '#1e293b', borderRadius: '4px' }}>
              <div
                style={{
                  position: 'absolute',
                  left: `${left}%`,
                  width: `${width}%`,
                  height: '100%',
                  background: span.status === 'error' ? '#ef4444' : '#3b82f6',
                  borderRadius: '4px',
                  opacity: 0.8,
                }}
              />
            </div>
            {span.events.length > 0 && (
              <div style={{ fontSize: '0.75rem', color: '#64748b', marginLeft: '1rem', marginTop: '0.25rem' }}>
                Events: {span.events.join(', ')}
              </div>
            )}
          </div>
        )
      })}
    </div>
  )
}
