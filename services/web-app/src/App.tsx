import { useState, useEffect } from 'react'

interface HealthStatus {
  status: string
}

function App() {
  const [health, setHealth] = useState<HealthStatus | null>(null)

  useEffect(() => {
    fetch('/api/v1/config')
      .then((res) => res.json())
      .then((data) => setHealth({ status: 'connected' }))
      .catch(() => setHealth({ status: 'disconnected' }))
  }, [])

  return (
    <div style={{ padding: '2rem', fontFamily: 'system-ui' }}>
      <h1>Polyforge Control Panel</h1>
      <p>Status: {health?.status ?? 'loading...'}</p>
    </div>
  )
}

export default App
