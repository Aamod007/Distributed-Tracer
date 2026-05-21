import { useState, useEffect, useCallback } from 'react'
import { getMetrics, MetricsResponse } from '../api/client'

export function useMetrics(pollingInterval = 5000) {
  const [metrics, setMetrics] = useState<MetricsResponse | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  const fetchMetrics = useCallback(async () => {
    try {
      const { data } = await getMetrics()
      setMetrics(data)
      setError(null)
    } catch (err) {
      setError(err as Error)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchMetrics()
    const interval = setInterval(fetchMetrics, pollingInterval)
    return () => clearInterval(interval)
  }, [fetchMetrics, pollingInterval])

  return { metrics, loading, error, refetch: fetchMetrics }
}
