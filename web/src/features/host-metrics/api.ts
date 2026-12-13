import type { HostMetrics } from './types'

export async function fetchHostMetrics(signal?: AbortSignal): Promise<HostMetrics> {
  const response = await fetch('/api/host/metrics', { signal })

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as
      | { error?: string }
      | null
    throw new Error(body?.error ?? `Request failed (${response.status})`)
  }

  return (await response.json()) as HostMetrics
}
