import {
  LineChart,
  Line,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  Legend,
  ResponsiveContainer,
} from 'recharts'

interface LatencyData {
  time: string
  p50: number
  p95: number
  p99: number
}

interface LatencyChartProps {
  serviceName: string
}

export default function LatencyChart({ serviceName }: LatencyChartProps) {
  const data: LatencyData[] = Array.from({ length: 12 }, (_, i) => ({
    time: `${i * 5}s`,
    p50: Math.random() * 50 + 10,
    p95: Math.random() * 100 + 50,
    p99: Math.random() * 200 + 100,
  }))

  return (
    <div>
      <h4 style={{ marginBottom: '0.5rem', color: '#94a3b8' }}>{serviceName}</h4>
      <ResponsiveContainer width="100%" height={200}>
        <LineChart data={data}>
          <CartesianGrid strokeDasharray="3 3" stroke="#475569" />
          <XAxis dataKey="time" stroke="#94a3b8" fontSize={12} />
          <YAxis stroke="#94a3b8" fontSize={12} unit="ms" />
          <Tooltip
            contentStyle={{
              background: '#334155',
              border: '1px solid #475569',
              borderRadius: '4px',
            }}
          />
          <Legend />
          <Line type="monotone" dataKey="p50" stroke="#22c55e" strokeWidth={2} dot={false} name="p50" />
          <Line type="monotone" dataKey="p95" stroke="#f59e0b" strokeWidth={2} dot={false} name="p95" />
          <Line type="monotone" dataKey="p99" stroke="#ef4444" strokeWidth={2} dot={false} name="p99" />
        </LineChart>
      </ResponsiveContainer>
    </div>
  )
}
