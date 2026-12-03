import { useEffect, useRef, useState } from "react"
import { normalizeOriginalImage } from "../lib/original-image"
import { Button } from "./ui/button"
import { Input } from "./ui/input"

function Preview({ file, number }: { file: File; number: number }) {
  const image = useRef<HTMLImageElement>(null)
  useEffect(() => {
    const url = URL.createObjectURL(file)
    if (image.current) image.current.src = url
    return () => URL.revokeObjectURL(url)
  }, [file])
  return <img ref={image} className="max-h-32 max-w-40 object-contain" alt={`原始记录附件 ${number} 预览`} />
}

export function OriginalRecordImages({
  files,
  maxFiles,
  disabled,
  onChange,
  onPendingChange,
}: {
  files: File[]
  maxFiles: number
  disabled: boolean
  onChange: (files: File[]) => void
  onPendingChange: (pending: boolean) => void
}) {
  const [error, setError] = useState("")
  const [busy, setBusy] = useState(false)

  async function select(selected: File[]) {
    setError("")
    setBusy(true)
    onPendingChange(true)
    try {
      if (selected.length > maxFiles) throw new Error(`最多上传 ${maxFiles} 张图片`)
      const normalized: File[] = []
      let total = 0
      for (const file of selected) {
        const jpeg = await normalizeOriginalImage(file, normalized.length + 1)
        total += jpeg.size
        if (total > 25 * 1024 * 1024) throw new Error("转换后的图片总计不能超过 25 MiB")
        normalized.push(jpeg)
      }
      onChange(normalized)
      onPendingChange(false)
    } catch (err) {
      setError(err instanceof Error ? err.message : "无法读取图片，请重新选择")
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="space-y-2">
      <Input
        type="file"
        multiple
        accept="image/png,image/jpeg,image/webp"
        aria-label="上传原始数据记录图片"
        disabled={disabled || busy}
        onChange={(event) => {
          const selected = Array.from(event.currentTarget.files ?? [])
          event.currentTarget.value = ""
          if (selected.length) void select(selected)
        }}
      />
      {busy && <p role="status">正在生成 JPEG 预览…</p>}
      {error && <p role="alert">{error}。请重新选择，或清空图片后继续。</p>}
      {files.length > 0 && (
        <div className="flex flex-wrap gap-3">
          {files.map((file, i) => (
            <Preview file={file} number={i + 1} key={file.name} />
          ))}
        </div>
      )}
      {(error || files.length > 0) && (
        <Button type="button" variant="outline" disabled={busy || disabled} onClick={() => void select([])}>
          清空图片
        </Button>
      )}
    </div>
  )
}
