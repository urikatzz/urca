import { useState } from 'react'
import { signIn } from './api'

export function SignIn({ onDone }: { onDone(): void }) {
  const [key, setKey] = useState('')
  const [error, setError] = useState('')

  const submit = async (): Promise<void> => {
    try {
      await signIn(key)
      onDone()
    } catch (e) {
      setError((e as Error).message)
    }
  }

  return (
    <form className="sign-in" onSubmit={(e) => { e.preventDefault(); void submit() }}>
      <img src="/icon.svg" alt="" width="88" height="88" />
      <h1>Urca</h1>
      <p>On your Mac, run <code>urca link</code> and scan the code, or paste the key here.</p>
      <input id="key" type="password" autoComplete="current-password" value={key} aria-label="Access key" onChange={(e) => setKey(e.target.value)} />
      {error && <p className="notice error" role="alert">{error}</p>}
      <button type="submit">Sign in</button>
    </form>
  )
}
