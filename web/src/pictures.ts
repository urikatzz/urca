/** Agents see no more detail than this, and a smaller file uploads faster. */
const MOST_PIXELS = 2576
const THUMBNAIL = 112

/** There is no thumbnail for a picture that this browser cannot open. */
export type Prepared = { content: Blob; thumbnail?: string }

/** Size that fits in a square of `most`, without enlarging. */
export function fitInside(width: number, height: number, most: number): { width: number; height: number } {
  const scale = Math.min(1, most / Math.max(width, height))
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

function draw(image: ImageBitmap, most: number): HTMLCanvasElement {
  const canvas = document.createElement('canvas')
  Object.assign(canvas, fitInside(image.width, image.height, most))
  canvas.getContext('2d')!.drawImage(image, 0, 0, canvas.width, canvas.height)
  return canvas
}

/**
 * Makes a picture ready to upload. A photo is drawn again, which also leaves out
 * where and when it was taken. One that cannot be opened here goes as it is,
 * because the Mac may have a program for it.
 */
export async function prepare(file: Blob): Promise<Prepared> {
  let image: ImageBitmap
  try {
    image = await createImageBitmap(file)
  } catch {
    return { content: file }
  }
  try {
    const thumbnail = draw(image, THUMBNAIL).toDataURL('image/webp', 0.7)
    const keep = (file.type === 'image/png' || file.type === 'image/gif') && Math.max(image.width, image.height) <= MOST_PIXELS
    if (keep) return { content: file, thumbnail }
    const type = file.type === 'image/png' ? 'image/png' : 'image/jpeg'
    const content = await new Promise<Blob | null>((done) => draw(image, MOST_PIXELS).toBlob(done, type, 0.9))
    if (!content) throw new Error('This picture is too large for this device.')
    return { content, thumbnail }
  } finally {
    image.close()
  }
}
