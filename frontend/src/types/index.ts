export interface SSHServer {
  id: string
  name: string
  host: string
  port: number
  user: string
  password: string
  status: string
  lastCheck: string
}

export interface ServerStats {
  cpuPercent: string
  memUsed: string
  memTotal: string
  memPercent: string
  diskUsed: string
  diskTotal: string
  diskPercent: string
  loadAvg: string
  uptime: string
  netRx: string
  netTx: string
}

export interface ServerDetail {
  server: SSHServer | null
  stats: ServerStats | null
  error: string
}

export interface NewServerForm {
  name: string
  host: string
  port: number
  user: string
  password: string
}
