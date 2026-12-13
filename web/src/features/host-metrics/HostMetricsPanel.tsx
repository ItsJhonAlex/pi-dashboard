import { formatBytes } from '../../shared/formatBytes'
import type { HostMetrics } from './types'
import './HostMetricsPanel.css'

type HostMetricsPanelProps = {
  metrics: HostMetrics | null
  error: string | null
}

function formatUptime(seconds: number) {
  const days = Math.floor(seconds / 86_400)
  const hours = Math.floor((seconds % 86_400) / 3_600)
  const minutes = Math.floor((seconds % 3_600) / 60)
  return days > 0 ? `${days} d ${hours} h` : `${hours} h ${minutes} min`
}

function HostMetricsPanel({ metrics, error }: HostMetricsPanelProps) {
  return (
    <section className="host-section" id="host">
      <div className="host-section-heading">
        <div>
          <h2>Métricas del host</h2>
          <p>
            {metrics
              ? `${metrics.hostname || 'Host'}${metrics.platform ? ` · ${metrics.platform}` : ''}`
              : 'Sistema donde se ejecuta la API'}
          </p>
        </div>
        {metrics && <span className="host-uptime">Activo {formatUptime(metrics.uptimeSeconds)}</span>}
      </div>

      {error && <div className="host-error" role="status">No se pudieron leer las métricas: {error}</div>}

      <div className="host-metrics-grid">
        <HostMetricCard
          label="CPU"
          value={metrics ? `${metrics.cpuPercent.toFixed(1)}%` : '—'}
          percent={metrics?.cpuPercent ?? 0}
          detail={metrics?.loadAverage
            ? `Carga media: ${metrics.loadAverage.oneMinute.toFixed(2)} · ${metrics.loadAverage.fiveMinutes.toFixed(2)} · ${metrics.loadAverage.fifteenMinutes.toFixed(2)}`
            : 'Uso actual del procesador'}
          tone="green"
        />
        <HostMetricCard
          label="MEMORIA"
          value={metrics ? `${metrics.memoryPercent.toFixed(1)}%` : '—'}
          percent={metrics?.memoryPercent ?? 0}
          detail={metrics ? `${formatBytes(metrics.memoryUsedBytes)} de ${formatBytes(metrics.memoryTotalBytes)}` : 'RAM utilizada'}
          tone="blue"
        />
        <HostMetricCard
          label="DISCO DEL SISTEMA"
          value={metrics ? `${metrics.diskPercent.toFixed(1)}%` : '—'}
          percent={metrics?.diskPercent ?? 0}
          detail={metrics ? `${formatBytes(metrics.diskUsedBytes)} de ${formatBytes(metrics.diskTotalBytes)}` : 'Espacio utilizado'}
          tone="violet"
        />
        <HostMetricCard
          label="TEMPERATURA"
          value={metrics?.temperatureC != null ? `${metrics.temperatureC.toFixed(1)} °C` : '—'}
          percent={metrics?.temperatureC != null ? (metrics.temperatureC / 85) * 100 : 0}
          detail={metrics?.temperatureC != null ? 'Sensor del sistema' : 'Sensor no disponible'}
          tone="amber"
        />
      </div>
    </section>
  )
}

type HostMetricCardProps = {
  label: string
  value: string
  percent: number
  detail: string
  tone: 'green' | 'blue' | 'violet' | 'amber'
}

function HostMetricCard({ label, value, percent, detail, tone }: HostMetricCardProps) {
  const safePercent = Number.isFinite(percent) ? Math.max(0, percent) : 0

  return (
    <article className="host-metric-card">
      <div className="host-metric-topline">
        <span className={`host-metric-mark host-metric-mark-${tone}`} />
        <span className="host-metric-label">{label}</span>
      </div>
      <div className="host-metric-value">{value}</div>
      <div className="host-metric-track">
        <span className={`host-metric-fill host-metric-fill-${tone}`} style={{ width: `${Math.min(safePercent, 100)}%` }} />
      </div>
      <div className="host-metric-detail">{detail}</div>
    </article>
  )
}

export { HostMetricsPanel }
