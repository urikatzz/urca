const HOLD_TIME = 450
const REST_DISTANCE = 8

/**
 * Reports a finger that rests on the element. The rest of that touch is then
 * kept from everything else, so it neither scrolls nor counts as a tap. Listen
 * with this before other touch handlers of the same element.
 */
export function touchHold(element: HTMLElement, hold: (clientY: number) => void): () => void {
  const listening = new AbortController()
  let timer = 0
  let held = false
  let x = 0
  let y = 0

  const start = (event: TouchEvent): void => {
    window.clearTimeout(timer)
    held = false
    if (event.touches.length > 1) return
    const touch = event.touches[0]!
    x = touch.clientX
    y = touch.clientY
    timer = window.setTimeout(() => {
      held = true
      hold(y)
    }, HOLD_TIME)
  }

  const keep = (event: Event): void => {
    if (event.cancelable) event.preventDefault()
    event.stopImmediatePropagation()
  }

  const move = (event: TouchEvent): void => {
    if (held) return keep(event)
    const touch = event.touches[0]!
    if (Math.hypot(touch.clientX - x, touch.clientY - y) >= REST_DISTANCE) window.clearTimeout(timer)
  }

  const end = (event: TouchEvent): void => {
    window.clearTimeout(timer)
    if (held) keep(event)
  }

  const options = { capture: true, signal: listening.signal }
  element.addEventListener('touchstart', start, { ...options, passive: true })
  element.addEventListener('touchmove', move, { ...options, passive: false })
  element.addEventListener('touchend', end, { ...options, passive: false })
  element.addEventListener('touchcancel', end, options)
  return () => {
    window.clearTimeout(timer)
    listening.abort()
  }
}
