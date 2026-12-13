import type { ContainersResponse } from './types'

export async function fetchContainers(
  signal?: AbortSignal,
): Promise<ContainersResponse> {
  const response = await fetch('/api/containers', { signal })

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as
      | { error?: string }
      | null
    throw new Error(body?.error ?? `Request failed (${response.status})`)
  }

  return (await response.json()) as ContainersResponse
}
