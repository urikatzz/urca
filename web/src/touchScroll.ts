const FRICTION = 0.95
const STOP_SPEED = 0.02
const TAP_DISTANCE = 8

/**
 * Turns finger movement into scrolled lines, with momentum. Everything happens
 * on the phone, so it stays smooth on a slow connection.
 */
export function touchScroll(element: HTMLElement, lineHeight: () => number, scroll: (lines: number) => void): () => void {
  let lastY = 0
  let lastTime = 0
  let speed = 0 // pixels per millisecond
  let rest = 0
  let moved = false
  let frame = 0

  const move = (pixels: number): void => {
    rest += pixels / lineHeight()
    const lines = Math.trunc(rest)
    if (lines !== 0) {
      rest -= lines
      scroll(lines)
    }
  }

  const start = (event: TouchEvent): void => {
    cancelAnimationFrame(frame)
    lastY = event.touches[0]!.clientY
    lastTime = event.timeStamp
    speed = rest = 0
    moved = false
  }

  const drag = (event: TouchEvent): void => {
    const y = event.touches[0]!.clientY
    const distance = lastY - y
    if (!moved && Math.abs(distance) < TAP_DISTANCE) return
    moved = true
    event.preventDefault()
    event.stopPropagation()
    const elapsed = Math.max(1, event.timeStamp - lastTime)
    speed = 0.7 * (distance / elapsed) + 0.3 * speed
    lastY = y
    lastTime = event.timeStamp
    move(distance)
  }

  const end = (event: TouchEvent): void => {
    if (!moved) return
    event.preventDefault() // Otherwise the browser also reports a tap.
    if (event.timeStamp - lastTime > 80) return // The finger rested before lifting.
    let previous = performance.now()
    const glide = (now: number): void => {
      const elapsed = Math.min(now - previous, 50)
      previous = now
      move(speed * elapsed)
      speed *= FRICTION ** (elapsed / 16)
      if (Math.abs(speed) > STOP_SPEED) frame = requestAnimationFrame(glide)
    }
    frame = requestAnimationFrame(glide)
  }

  element.addEventListener('touchstart', start, { passive: true, capture: true })
  element.addEventListener('touchmove', drag, { passive: false, capture: true })
  element.addEventListener('touchend', end, { passive: false, capture: true })
  return () => {
    cancelAnimationFrame(frame)
    element.removeEventListener('touchstart', start, { capture: true })
    element.removeEventListener('touchmove', drag, { capture: true })
    element.removeEventListener('touchend', end, { capture: true })
  }
}
