export async function readApi<T>(response: Response): Promise<T> {
  if ([502, 503, 504].includes(response.status)) {
    throw new Error("报告后端暂时无法连接，请检查服务状态后重试")
  }
  const body = (await response.json().catch(() => null)) as (T & { error?: string }) | null
  if (!response.ok) throw new Error(body?.error ?? `请求失败（HTTP ${response.status}）`)
  if (!body) throw new Error("服务器没有返回有效结果")
  return body
}

export async function apiFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  try {
    return await fetch(input, init)
  } catch {
    throw new Error("无法连接报告服务；本地开发请确认 pnpm dev 正在运行")
  }
}
