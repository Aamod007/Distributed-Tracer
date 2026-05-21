import { useState } from 'react'
import { useMetrics } from '../hooks/useMetrics'
import ServiceMap from './ServiceMap'
import LatencyChart from './LatencyChart'

export default function ServiceOverview() {
  const { metrics, loading } = useMetrics()
  const [selectedTrace, setSelectedTrace] = useState<any>(null)

  if (loading) {
    return <div style={{ padding: '2rem' }}>Loading metrics...</div>
  }

  return (
    <div>
      <h2>Service Overview</h2>

      <div className="card">
        <h3>Service Dependency Map</h3>
        {metrics && <ServiceMap dependencies={metrics.dependencies} />}
      </div>

      <div className="grid">
        {metrics?.services.map(service => (
          <div key={service.name} className="card">
            <LatencyChart serviceName={service.name} />
          </div>
        ))}
      </div>

      <div className="card">
        <h3>Service Status</h3>
        <table>
          <thead>
            <tr>
              <th>Service</th>
              <th>Port</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {metrics?.services.map(service => (
              <tr key={service.name}>
                <td>{service.name}</td>
                <td>{service.port}</td>
                <td className={service.status === 'healthy' ? 'status-ok' : 'status-error'}>
                  {service.status}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  )
}
