const rasterTypes = ['image/png', 'image/jpeg', 'image/webp']
const maxEdge = 1600
const maxBytes = 2 * 1024 * 1024

export function imageSize(bytes) {
  return bytes < 1024 * 1024 ? Math.max(1, Math.round(bytes / 1024)) + ' KB' : (bytes / 1024 / 1024).toFixed(1) + ' MB'
}

export async function prepareImage(file) {
  if (!rasterTypes.includes(file.type)) throw new Error('Pilih gambar JPG, PNG, atau WebP.')
  if (!file.size || file.size > 20 * 1024 * 1024) throw new Error('Ukuran gambar harus di bawah 20 MB.')
  const bitmap = await createImageBitmap(file).catch(() => { throw new Error('Gambar tidak dapat dibaca.') })
  try {
    let scale = Math.min(1, maxEdge / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    let compressed
    do {
      canvas.width = Math.max(1, Math.round(bitmap.width * scale))
      canvas.height = Math.max(1, Math.round(bitmap.height * scale))
      canvas.getContext('2d').drawImage(bitmap, 0, 0, canvas.width, canvas.height)
      compressed = await new Promise(resolve => canvas.toBlob(resolve, 'image/webp', 0.78))
      if (!compressed) throw new Error('Gambar gagal dikompres. Coba gambar lain.')
      // Reuse small originals only after verifying the raster signature.
      if (scale === 1 && file.size < compressed.size && file.size <= maxBytes) {
        const bytes = new Uint8Array(await file.slice(0, 12).arrayBuffer())
        const tag = String.fromCharCode(...bytes)
        if ((file.type === 'image/png' && tag.startsWith('\x89PNG\r\n\x1a\n')) ||
            (file.type === 'image/jpeg' && bytes[0] === 255 && bytes[1] === 216 && bytes[2] === 255) ||
            (file.type === 'image/webp' && tag.startsWith('RIFF') && tag.slice(8) === 'WEBP')) compressed = file
      }
      scale *= 0.75
    } while (compressed.size > maxBytes && canvas.width + canvas.height > 2)
    const url = await new Promise((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(reader.result)
      reader.onerror = () => reject(new Error('Berkas gambar gagal dibaca.'))
      reader.readAsDataURL(compressed)
    })
    return { url, bytes: compressed.size, alt: file.name.replace(/\.[^.]+$/, '') || 'Gambar' }
  } finally {
    bitmap.close()
  }
}
