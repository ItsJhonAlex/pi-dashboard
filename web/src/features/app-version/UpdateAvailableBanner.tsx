import './UpdateAvailableBanner.css'

type UpdateAvailableBannerProps = {
  version: string
  onReload: () => void
  onDismiss: () => void
}

function UpdateAvailableBanner({ version, onReload, onDismiss }: UpdateAvailableBannerProps) {
  return (
    <div className="update-banner" role="status" aria-live="polite">
      <div>
        <strong>Nueva versión disponible</strong>
        <p>
          Hay un despliegue más reciente en el servidor ({version}). Recarga para obtener la
          última interfaz.
        </p>
      </div>
      <div className="update-banner-actions">
        <button className="update-banner-secondary" type="button" onClick={onDismiss}>
          Más tarde
        </button>
        <button className="update-banner-primary" type="button" onClick={onReload}>
          Recargar ahora
        </button>
      </div>
    </div>
  )
}

export { UpdateAvailableBanner }