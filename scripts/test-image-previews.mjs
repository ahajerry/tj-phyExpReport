import assert from "node:assert/strict"

// Run against the actual upload control. Each case starts with no attachments.
export async function checkImagePreviews(page) {
  const input = page.getByLabel("上传原始数据记录图片")
  const preview = page.getByAltText("原始记录附件 1 预览")
  const clear = page.getByRole("button", { name: "清空图片" })
  const samples = await page.evaluate(() => {
    const canvas = document.createElement("canvas")
    canvas.width = 3200
    canvas.height = 160
    const png = canvas.toDataURL("image/png").split(",")[1]
    canvas.width = 12
    canvas.height = 8
    const webp = canvas.toDataURL("image/webp").split(",")[1]
    const jpeg = canvas.toDataURL("image/jpeg").split(",")[1]
    return { png, webp, jpeg }
  })

  const oriented = Buffer.from(samples.jpeg, "base64")
  // APP1 EXIF, little-endian TIFF IFD with one Orientation tag (6 = rotate clockwise).
  const exif = Buffer.from("ffe1002245786966000049492a0008000000010012010300010000000600000000000000", "hex")
  const jpeg = Buffer.concat([oriented.subarray(0, 2), exif, oriented.subarray(2)])
  for (const [format, bytes, width, height] of [
    ["png", Buffer.from(samples.png, "base64"), 3000, 150],
    ["jpeg", jpeg, 8, 12],
    ["webp", Buffer.from(samples.webp, "base64"), 12, 8],
  ]) {
    await input.setInputFiles({ name: `record.${format}`, mimeType: `image/${format}`, buffer: bytes })
    const actual = await preview.evaluate(async (image) => {
      await image.decode()
      const canvas = document.createElement("canvas")
      const ctx = canvas.getContext("2d")
      ctx.drawImage(image, 0, 0, 1, 1)
      const response = await fetch(image.src)
      return {
        width: image.naturalWidth,
        height: image.naturalHeight,
        mime: (await response.blob()).type,
        pixel: Array.from(ctx.getImageData(0, 0, 1, 1).data),
      }
    })
    assert.deepEqual([actual.mime, actual.width, actual.height], ["image/jpeg", width, height])
    if (format !== "jpeg")
      assert.deepEqual(actual.pixel, [255, 255, 255, 255], "transparent input should be white")
    await clear.click()
    await preview.waitFor({ state: "detached" })
  }
  await input.setInputFiles({ name: "fake.png", mimeType: "image/png", buffer: Buffer.from("broken") })
  await page.getByRole("alert").filter({ hasText: "请选择 PNG、JPEG 或 WebP 图片" }).waitFor()
  assert.equal(await page.getByRole("button", { name: "生成实验报告" }).isDisabled(), true)
  await clear.click()
}
