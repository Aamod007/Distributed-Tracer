import axios from 'axios'

const api = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

export interface MetricsResponse {
  services: ServiceInfo[]
  dependencies: DependencyInfo[]
  timestamp: number
}

export interface ServiceInfo {
  name: string
  port: number
  status: string
}

export interface DependencyInfo {
  source: string
  target: string
  type: string
}

export interface ChaosRequest {
  service: string
  type: string
  value: number
  duration: number
}

export interface ChaosStatus {
  active_chaos: Record<string, ChaosRequest>
}

export const getMetrics = () => api.get<MetricsResponse>('/metrics')
export const getChaosStatus = () => api.get<ChaosStatus>('/chaos')
export const injectChaos = (req: ChaosRequest) => api.post('/chaos', req)
export const clearChaos = (service: string) => api.delete(`/chaos/${service}`)

export const createOrder = (data: { user_id: string; item: string; amount: number }) =>
  axios.post('/orders', data, { baseURL: '' })

export default api
