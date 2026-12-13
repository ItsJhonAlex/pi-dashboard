export type AppVersion = {
  version: string
}

export async function fetchAppVersion(signal?: AbortSignal): Promise<AppVersion> {
  const response = await fetch('/api/version', {
    signal,
    cache: 'no-store',
    headers: { Accept: 'application/json' },
  })

  if (!response.ok) {
    throw new Error(`version ${response.status}`)
  }

  return (await response.json()) as AppVersion
}