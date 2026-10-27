import { ShareIcon } from './Icons'

export default function Controls({ canShare, onReset, onShare }) {
  return (
    <div className="controls">
      <button type="button" className="btn" onClick={onReset}>
        Limpiar
      </button>
      <button
        type="button"
        className="btn btn--primary"
        onClick={onShare}
        disabled={!canShare}
      >
        <ShareIcon />
        Compartir
      </button>
    </div>
  )
}
