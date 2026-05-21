import { NavLink, Routes, Route } from 'react-router-dom'
import ServiceOverview from './components/ServiceOverview'
import TraceExplorer from './components/TraceExplorer'
import ChaosPanel from './components/ChaosPanel'

export default function App() {
  return (
    <div className="app">
      <aside className="sidebar">
        <h1>Distributed Tracer</h1>
        <nav>
          <NavLink to="/" end className={({ isActive }) => isActive ? 'active' : ''}>
            Service Overview
          </NavLink>
          <NavLink to="/traces" className={({ isActive }) => isActive ? 'active' : ''}>
            Trace Explorer
          </NavLink>
          <NavLink to="/chaos" className={({ isActive }) => isActive ? 'active' : ''}>
            Chaos Control
          </NavLink>
        </nav>
      </aside>
      <main className="main">
        <Routes>
          <Route path="/" element={<ServiceOverview />} />
          <Route path="/traces" element={<TraceExplorer />} />
          <Route path="/chaos" element={<ChaosPanel />} />
        </Routes>
      </main>
    </div>
  )
}
