import '@xterm/xterm/css/xterm.css'
import { createRoot } from 'react-dom/client'
import { signIn } from './api'
import { App } from './App'
import './styles.css'

/** The link from `urca link` carries the key after the #, which is never sent in a request or logged. */
async function useKeyFromLink(): Promise<void> {
  const key = location.hash.match(/^#key=(.+)$/)?.[1]
  if (!key) return
  history.replaceState(null, '', '/')
  await signIn(decodeURIComponent(key)).catch(() => undefined) // The sign-in page shows up instead.
}

if ('serviceWorker' in navigator) void navigator.serviceWorker.register('/sw.js').catch(() => undefined)
void useKeyFromLink().then(() => createRoot(document.getElementById('root')!).render(<App />))
