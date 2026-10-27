export default function Notice({ tone = 'info', children, action }) {
  return (
    <div className={`notice notice--${tone}`} role={tone === 'error' ? 'alert' : 'status'}>
      <span className="notice__text">{children}</span>
      {action}
    </div>
  )
}
