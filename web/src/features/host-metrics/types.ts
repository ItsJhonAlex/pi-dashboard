export type HostMetrics = {
  hostname: string
  platform: string
  cpuPercent: number
  memoryUsedBytes: number
  memoryTotalBytes: number
  memoryPercent: number
  diskUsedBytes: number
  diskTotalBytes: number
  diskPercent: number
  temperatureC?: number
  loadAverage?: {
    oneMinute: number
    fiveMinutes: number
    fifteenMinutes: number
  }
  uptimeSeconds: number
}
