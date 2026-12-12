import { useEffect, useState } from 'react'
import { getHealth } from '../api/client'

type Status = 'checking' | 'online' | 'offline'

const POLL_INTERVAL_MS = 5000

const LABELS: Record<Status, string> = {
  checking: 'Connecting…',
  online: 'Backend online',
  offline: 'Backend offline',
}

// Small indicator showing whether the Go backend is reachable. Polls /api/health periodically
// so it recovers automatically when the server is started after the page was opened.
export function BackendStatus() {
  const [status, setStatus] = useState<Status>('checking')

  useEffect(() => {
    let controller = new AbortController()

    const check = () => {
      controller.abort()
      controller = new AbortController()
      getHealth(controller.signal)
        .then(() => setStatus('online'))
        .catch((err: unknown) => {
          if (err instanceof DOMException && err.name === 'AbortError') return
          setStatus('offline')
        })
    }

    check()
    const timer = setInterval(check, POLL_INTERVAL_MS)
    return () => {
      clearInterval(timer)
      controller.abort()
    }
  }, [])

  return (
    <span className={`backend-status backend-status--${status}`}>
      <span className="backend-status__dot" aria-hidden="true" />
      {LABELS[status]}
    </span>
  )
}
