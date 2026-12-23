import { useCallback, useEffect, useState } from 'react'
import { parseSizes, type Sizes } from './sizes'

const KEY = 'urca-sizes'

/** Remembers the sizes on this device. */
export function useSizes(): [Sizes, (change: Partial<Sizes>) => void] {
  const [sizes, setSizes] = useState(() => parseSizes(localStorage.getItem(KEY)))
  useEffect(() => localStorage.setItem(KEY, JSON.stringify(sizes)), [sizes])
  const change = useCallback((next: Partial<Sizes>) => setSizes((now) => ({ ...now, ...next })), [])
  return [sizes, change]
}
