export type ContainerPort = {
  privatePort: number
  publicPort: number
  type: string
}

export type Container = {
  id: string
  name: string
  image: string
  state: string
  status: string
  ports: ContainerPort[]
  resources?: {
    cpuPercent: number
    memoryBytes: number
    memoryLimitBytes: number
    memoryPercent: number
  }
}

export type ContainersResponse = {
  items: Container[]
}
