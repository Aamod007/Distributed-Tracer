import { useState, useEffect, useCallback } from 'react'
import { getChaosStatus, ChaosStatus } from '../api/client'

export function useChaosStatus(pollingInterval = 3000) {
  const [status, setStatus] = useState<ChaosStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<Error | null>(null)

  const fetchStatus = useCallback(async () => {
    try {
      const { data } = await getChaosStatus()
      setStatus(data)
      setError(null)
    } catch (err) {
      setError(err as Error)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    fetchStatus()
    const interval = setInterval(fetchStatus, pollingInterval)
    return () => clearInterval(interval)
  }, [fetchStatus, pollingInterval])

  return { status, loading, error, refetch: fetchStatus }
}
