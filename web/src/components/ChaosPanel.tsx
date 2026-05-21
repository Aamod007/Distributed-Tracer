import { useState } from 'react'
import { injectChaos, ChaosRequest } from '../api/client'
import { useChaosStatus } from '../hooks/useTraces'

const SERVICES = ['gateway', 'user', 'order', 'payment']
const CHAOS_TYPES = [
  { value: 'latency', label: 'Latency', default: 2000 },
  { value: 'error_rate', label: 'Error Rate', default: 0.5 },
]

export default function ChaosPanel() {
  const { status, refetch } = useChaosStatus()
  const [form, setForm] = useState<ChaosRequest>({
    service: 'payment',
    type: 'latency',
    value: 2000,
    duration: 30,
  })
  const [loading, setLoading] = useState(false)
  const [message, setMessage] = useState('')

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setMessage('')
    try {
      await injectChaos(form)
      setMessage(`Chaos injected: ${form.type} on ${form.service}`)
      refetch()
    } catch {
      setMessage('Failed to inject chaos')
    } finally {
      setLoading(false)
    }
  }

  const activeChaos = status?.active_chaos || {}
  const hasActiveChaos = Object.keys(activeChaos).length > 0

  return (
    <div>
      <h2>Chaos Control Panel</h2>

      <div className={`chaos-indicator ${hasActiveChaos ? 'active' : 'inactive'}`} style={{ marginBottom: '1.5rem' }}>
        {hasActiveChaos ? '⚠ Chaos Active' : '✓ All Clear'}
      </div>

      <div className="grid">
        <div className="card">
          <h3>Inject Chaos</h3>
          <form onSubmit={handleSubmit} style={{ display: 'flex', flexDirection: 'column', gap: '1rem' }}>
            <div>
              <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>Service</label>
              <select
                value={form.service}
                onChange={e => setForm({ ...form, service: e.target.value })}
                style={{ width: '100%', padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
              >
                {SERVICES.map(s => <option key={s} value={s}>{s}</option>)}
              </select>
            </div>

            <div>
              <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>Type</label>
              <select
                value={form.type}
                onChange={e => {
                  const chaosType = CHAOS_TYPES.find(t => t.value === e.target.value)
                  setForm({ ...form, type: e.target.value, value: chaosType?.default || 0 })
                }}
                style={{ width: '100%', padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
              >
                {CHAOS_TYPES.map(t => <option key={t.value} value={t.value}>{t.label}</option>)}
              </select>
            </div>

            <div>
              <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>
                Value ({form.type === 'latency' ? 'ms' : 'rate'})
              </label>
              <input
                type="number"
                value={form.value}
                onChange={e => setForm({ ...form, value: parseFloat(e.target.value) })}
                step={form.type === 'error_rate' ? 0.1 : 100}
                style={{ width: '100%', padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
              />
            </div>

            <div>
              <label style={{ display: 'block', marginBottom: '0.5rem', color: '#94a3b8' }}>Duration (seconds)</label>
              <input
                type="number"
                value={form.duration}
                onChange={e => setForm({ ...form, duration: parseInt(e.target.value) })}
                style={{ width: '100%', padding: '0.5rem', background: '#334155', border: '1px solid #475569', borderRadius: '4px', color: '#f1f5f9' }}
              />
            </div>

            <button type="submit" className="btn btn-danger" disabled={loading}>
              {loading ? 'Injecting...' : 'Inject Chaos'}
            </button>
          </form>

          {message && (
            <p style={{ marginTop: '1rem', color: message.includes('Failed') ? '#ef4444' : '#22c55e' }}>
              {message}
            </p>
          )}
        </div>

        <div className="card">
          <h3>Active Chaos</h3>
          {Object.keys(activeChaos).length === 0 ? (
            <p style={{ color: '#64748b' }}>No active chaos injections</p>
          ) : (
            <table>
              <thead>
                <tr>
                  <th>Service</th>
                  <th>Type</th>
                  <th>Value</th>
                </tr>
              </thead>
              <tbody>
                {Object.entries(activeChaos).map(([service, chaos]) => (
                  <tr key={service}>
                    <td>{service}</td>
                    <td>{chaos.type}</td>
                    <td>{chaos.value}{chaos.type === 'latency' ? 'ms' : ''}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      </div>
    </div>
  )
}
