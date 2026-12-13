import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { fetchContainers } from './api'
import type { Container } from './types'
import { fetchHostMetrics } from '../host-metrics/api'
import { HostMetricsPanel } from '../host-metrics/HostMetricsPanel'
import type { HostMetrics } from '../host-metrics/types'
import { fetchAppVersion } from '../app-version/api'
import { UpdateAvailableBanner } from '../app-version/UpdateAvailableBanner'
import { formatBytes } from '../../shared/formatBytes'
import './ContainerDashboard.css'

type StateFilter = 'all' | 'running' | 'other'

function isRunning(container: Container) {
  return container.state.toLowerCase() === 'running'
}

function ContainerDashboard() {
  const [containers, setContainers] = useState<Container[]>([])
  const [hostMetrics, setHostMetrics] = useState<HostMetrics | null>(null)
  const [hostMetricsError, setHostMetricsError] = useState<string | null>(null)
  const [query, setQuery] = useState('')
  const [stateFilter, setStateFilter] = useState<StateFilter>('all')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null)
  const [updateVersion, setUpdateVersion] = useState<string | null>(null)
  const [updateDismissed, setUpdateDismissed] = useState(false)
  const loadedAppVersion = useRef<string | null>(null)

  const refresh = useCallback(async (signal?: AbortSignal) => {
    const [containersResult, hostResult, versionResult] = await Promise.allSettled([
      fetchContainers(signal),
      fetchHostMetrics(signal),
      fetchAppVersion(signal),
    ])

    if (signal?.aborted) return

    if (containersResult.status === 'fulfilled') {
      setContainers(containersResult.value.items)
      setError(null)
    } else {
      setError(containersResult.reason instanceof Error
        ? containersResult.reason.message
        : 'No se pudieron cargar los contenedores')
    }

    if (hostResult.status === 'fulfilled') {
      setHostMetrics(hostResult.value)
      setHostMetricsError(null)
    } else {
      setHostMetricsError(hostResult.reason instanceof Error
        ? hostResult.reason.message
        : 'No se pudieron cargar las métricas del host')
    }

    if (versionResult.status === 'fulfilled') {
      const currentVersion = versionResult.value.version
      if (loadedAppVersion.current === null) {
        loadedAppVersion.current = currentVersion
      } else if (
        !updateDismissed &&
        currentVersion !== loadedAppVersion.current
      ) {
        setUpdateVersion(currentVersion)
      }
    }

    setLastUpdated(new Date())
    setLoading(false)
  }, [updateDismissed])

  useEffect(() => {
    const controller = new AbortController()
    const initialLoad = window.setTimeout(() => {
      void refresh(controller.signal)
    }, 0)
    const interval = window.setInterval(() => void refresh(), 15_000)

    return () => {
      controller.abort()
      window.clearTimeout(initialLoad)
      window.clearInterval(interval)
    }
  }, [refresh])

  const runningCount = containers.filter(isRunning).length
  const otherCount = containers.length - runningCount
  const filteredContainers = useMemo(() => {
    const normalizedQuery = query.trim().toLowerCase()

    return containers.filter((container) => {
      const matchesState =
        stateFilter === 'all' ||
        (stateFilter === 'running' && isRunning(container)) ||
        (stateFilter === 'other' && !isRunning(container))
      const matchesQuery =
        normalizedQuery.length === 0 ||
        [container.name, container.image, container.status]
          .join(' ')
          .toLowerCase()
          .includes(normalizedQuery)

      return matchesState && matchesQuery
    })
  }, [containers, query, stateFilter])

  return (
    <main className="dashboard-shell">
      {updateVersion && !updateDismissed && (
        <UpdateAvailableBanner
          version={updateVersion}
          onReload={() => window.location.reload()}
          onDismiss={() => setUpdateDismissed(true)}
        />
      )}
      <aside className="sidebar">
        <a className="brand" href="/" aria-label="Pi Dashboard home">
          <span className="brand-mark">P</span>
          <span>pi<span className="brand-light">dashboard</span></span>
        </a>
        <div className="sidebar-section-label">ESPACIO</div>
        <nav className="sidebar-nav" aria-label="Main navigation">
          <a className="nav-item nav-item-active" href="#containers">
            <span className="nav-icon">▦</span>Contenedores
            <span className="nav-count">{containers.length}</span>
          </a>
          <a className="nav-item" href="#host">
            <span className="nav-icon">⌁</span>Métricas del host
          </a>
        </nav>
        <div className="sidebar-footer">
          <span className={`connection-dot ${error ? 'connection-dot-offline' : ''}`} />
          <span>Conexión API</span>
          <span className={`connection-label ${error ? 'connection-offline' : ''}`}>
            {error ? 'Sin conexión' : loading ? 'Conectando' : 'En línea'}
          </span>
        </div>
      </aside>

      <section className="main-panel" id="containers">
        <header className="topbar">
          <div className="breadcrumb">Resumen <span>/</span> Contenedores</div>
          <div className="topbar-right">
            <span className="engine-indicator"><span /> Motor Docker</span>
            <span className="avatar" aria-label="Local user">A</span>
          </div>
        </header>

        <div className="page-content">
          <section className="page-heading">
            <div>
              <div className="eyebrow">INFRAESTRUCTURA</div>
              <h1>Contenedores</h1>
              <p className="page-description">
                Estado del motor Docker configurado para la API.
              </p>
            </div>
            <button
              className="refresh-button"
              type="button"
              onClick={() => void refresh()}
              disabled={loading}
            >
              <span className={loading ? 'refresh-icon spinning' : 'refresh-icon'}>↻</span>
              Actualizar
            </button>
          </section>

          <HostMetricsPanel metrics={hostMetrics} error={hostMetricsError} />

          {error && (
            <div className="error-banner" role="alert">
              <span className="error-mark">!</span>
              <div>
                <strong>No se pudieron cargar los contenedores</strong>
                <p>{error}. Comprueba que la API pueda acceder al motor Docker.</p>
              </div>
              <button type="button" onClick={() => void refresh()}>Reintentar</button>
            </div>
          )}

          <section className="summary-grid" aria-label="Container summary">
            <SummaryCard label="TOTAL" value={containers.length} note="En el motor configurado" icon="▦" tone="blue" />
            <SummaryCard label="EN EJECUCIÓN" value={runningCount} note="Activos ahora" icon="▶" tone="green" />
            <SummaryCard label="OTROS ESTADOS" value={otherCount} note="Detenidos o en transición" icon="Ⅱ" tone="amber" />
          </section>

          <section className="containers-section">
            <div className="section-heading">
              <div>
                <h2>Todos los contenedores</h2>
                <p>{lastUpdated ? `Actualizado ${lastUpdated.toLocaleTimeString()}` : 'Esperando la primera respuesta'}</p>
              </div>
              <label className="search-box">
                <span aria-hidden="true">⌕</span>
                <input
                  type="search"
                  placeholder="Buscar contenedores..."
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  aria-label="Buscar contenedores"
                />
                <kbd>/</kbd>
              </label>
            </div>

            <div className="filter-row" role="group" aria-label="Filtrar contenedores por estado">
              {([
                ['all', 'Todos', containers.length],
                ['running', 'En ejecución', runningCount],
                ['other', 'Otros estados', otherCount],
              ] as const).map(([filter, label, count]) => (
                <button
                  className={`filter-chip ${stateFilter === filter ? 'filter-chip-active' : ''}`}
                  key={filter}
                  type="button"
                  onClick={() => setStateFilter(filter)}
                >
                  {label}<span>{count}</span>
                </button>
              ))}
            </div>

            <div className="table-scroll">
              <table className="container-table">
                <thead>
                  <tr><th>NOMBRE</th><th>ESTADO</th><th>IMAGEN</th><th>RECURSOS</th><th>PUERTOS</th></tr>
                </thead>
                <tbody>
                  {filteredContainers.map((container) => (
                    <tr key={container.id}>
                      <td>
                        <div className="container-name-cell">
                          <span className={`container-state-icon ${isRunning(container) ? 'state-icon-running' : 'state-icon-other'}`}>
                            {isRunning(container) ? '▶' : 'Ⅱ'}
                          </span>
                          <div>
                            <div className="container-name">{container.name}</div>
                            <div className="container-id">{container.id.slice(0, 12)}</div>
                          </div>
                        </div>
                      </td>
                      <td>
                        <span className={`status-badge ${isRunning(container) ? 'status-running' : 'status-other'}`}>
                          <span />{container.state.toLowerCase() === 'running' ? 'En ejecución' : container.state}
                        </span>
                        <div className="status-detail">{container.status}</div>
                      </td>
                      <td><code className="image-name">{container.image}</code></td>
                      <td>
                        {container.resources ? (
                          <div className="resource-meters">
                            <ResourceMeter label="CPU" value={container.resources.cpuPercent} display={`${container.resources.cpuPercent.toFixed(1)}%`} />
                            <ResourceMeter
                              label="RAM"
                              value={container.resources.memoryPercent}
                              display={`${formatBytes(container.resources.memoryBytes)}${container.resources.memoryLimitBytes > 0 ? ` / ${formatBytes(container.resources.memoryLimitBytes)}` : ''}`}
                            />
                          </div>
                        ) : isRunning(container) ? (
                          <span className="no-ports">Sin datos</span>
                        ) : <span className="no-ports">—</span>}
                      </td>
                      <td>
                        {container.ports.length > 0 ? (
                          <div className="ports-list">
                            {container.ports.map((port, index) => (
                              <code key={`${port.privatePort}-${port.publicPort}-${port.type}-${index}`}>
                                {port.publicPort > 0 ? `${port.publicPort} → ` : ''}{port.privatePort}/{port.type}
                              </code>
                            ))}
                          </div>
                        ) : <span className="no-ports">—</span>}
                      </td>
                    </tr>
                  ))}
                  {!loading && filteredContainers.length === 0 && (
                    <tr>
                      <td className="empty-state" colSpan={5}>
                        {error ? 'Esperando conexión con Docker.' : 'Ningún contenedor coincide con este filtro.'}
                      </td>
                    </tr>
                  )}
                  {loading && containers.length === 0 && !error && (
                    <tr><td className="empty-state" colSpan={5}>Cargando contenedores…</td></tr>
                  )}
                </tbody>
              </table>
            </div>
            <footer className="table-footer">
              <span>Mostrando <strong>{filteredContainers.length}</strong> de <strong>{containers.length}</strong> contenedores</span>
              <span>Actualización automática cada 15 segundos</span>
            </footer>
          </section>
        </div>
      </section>
    </main>
  )
}

type SummaryCardProps = {
  label: string
  value: number
  note: string
  icon: string
  tone: 'blue' | 'green' | 'amber'
}

function SummaryCard({ label, value, note, icon, tone }: SummaryCardProps) {
  return (
    <article className="summary-card">
      <div className="summary-label">{label}</div>
      <div className="summary-value">{value}</div>
      <div className="summary-foot">{tone === 'green' && <span className="tiny-dot" />}{note}</div>
      <span className={`summary-icon summary-icon-${tone}`}>{icon}</span>
    </article>
  )
}

type ResourceMeterProps = {
  label: string
  value: number
  display: string
}

function ResourceMeter({ label, value, display }: ResourceMeterProps) {
  const safeValue = Number.isFinite(value) ? Math.max(0, value) : 0

  return (
    <div className="resource-meter">
      <div className="resource-meter-heading"><span>{label}</span><strong>{display}</strong></div>
      <div className="resource-track" aria-label={`${label} ${display}`}>
        <span style={{ width: `${Math.min(safeValue, 100)}%` }} />
      </div>
    </div>
  )
}

export { ContainerDashboard }
