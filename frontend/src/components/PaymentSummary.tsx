import type { components } from '../api/schema'

type PaymentSummary = components['schemas']['PaymentSummary']

interface PaymentSummaryProps {
  summary: PaymentSummary | null
  loading: boolean
}

export function PaymentSummaryWidget({ summary, loading }: PaymentSummaryProps) {
  if (loading || !summary) {
    return (
      <section className="summary-grid" aria-label="Payment summary">
        {[1, 2, 3, 4].map((i) => (
          <div key={i} className="summary-card skeleton" />
        ))}
      </section>
    )
  }

  return (
    <section className="summary-grid" aria-label="Payment summary">
      <article className="summary-card total">
        <p className="summary-label">Total Payments</p>
        <p className="summary-value">{summary.total}</p>
      </article>
      <article className="summary-card completed">
        <p className="summary-label">Completed</p>
        <p className="summary-value">{summary.completed}</p>
      </article>
      <article className="summary-card processing">
        <p className="summary-label">Processing</p>
        <p className="summary-value">{summary.processing}</p>
      </article>
      <article className="summary-card failed">
        <p className="summary-label">Failed</p>
        <p className="summary-value">{summary.failed}</p>
      </article>
    </section>
  )
}
