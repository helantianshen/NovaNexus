import { decode } from 'blurhash'

export function useBlurHash() {
  function renderToCanvas(hash: string, width = 200, height = 150): HTMLCanvasElement {
    const canvas = document.createElement('canvas')
    canvas.width = width
    canvas.height = height
    const ctx = canvas.getContext('2d')!
    const pixels = decode(hash, width, height)
    const imageData = ctx.createImageData(width, height)
    imageData.data.set(pixels)
    ctx.putImageData(imageData, 0, 0)
    return canvas
  }

  function toDataURL(hash: string, width = 32, height = 24): string {
    return renderToCanvas(hash, width, height).toDataURL()
  }

  return { renderToCanvas, toDataURL }
}
