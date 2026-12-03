// A report stores exactly the JPEG previewed by the student.
export async function normalizeOriginalImage(file: File, number: number): Promise<File> {
  const maxBytes = 8 * 1024 * 1024
  if (!file.size || file.size > maxBytes) throw new Error("每张原图须为 1 字节至 8 MiB")
  const header = new Uint8Array(await file.slice(0, 12).arrayBuffer())
  const png = [137, 80, 78, 71, 13, 10, 26, 10].every((b, index) => header[index] === b)
  const jpeg = header[0] === 255 && header[1] === 216 && header[2] === 255
  const webp =
    String.fromCharCode(...header.slice(0, 4)) === "RIFF" &&
    String.fromCharCode(...header.slice(8, 12)) === "WEBP"
  if (!png && !jpeg && !webp) throw new Error("请选择 PNG、JPEG 或 WebP 图片")
  const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" })
  try {
    if (bitmap.width * bitmap.height > 40_000_000) throw new Error("图片超过 4000 万像素")
    const scale = Math.min(1, 3000 / bitmap.width, 3600 / bitmap.height)
    const canvas = document.createElement("canvas")
    canvas.width = Math.max(1, Math.round(bitmap.width * scale))
    canvas.height = Math.max(1, Math.round(bitmap.height * scale))
    const ctx = canvas.getContext("2d", { alpha: false })
    if (!ctx) throw new Error("浏览器无法处理这张图片")
    ctx.fillStyle = "white"
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", 0.9))
    if (blob?.type !== "image/jpeg" || !blob.size || blob.size > maxBytes) {
      throw new Error("无法生成 8 MiB 以内的 JPEG，请缩小原图后重试")
    }
    return new File([blob], `original_${String(number).padStart(2, "0")}.jpg`, { type: blob.type })
  } finally {
    bitmap.close()
  }
}
