import { useNavigate } from 'react-router-dom'
import { PaymentSummaryWidget } from '../components/PaymentSummary'
import { PaymentTable } from '../components/PaymentTable'
import { StatusFilter } from '../components/StatusFilter'
import { usePayments } from '../hooks/usePayments'
import { useAuthStore } from '../store/authStore'
import { exportPaymentsPdf } from '../utils/exportPaymentsPdf'
import { canExportPdf } from '../utils/permissions'

export function DashboardPage() {
  const navigate = useNavigate()
  const role = useAuthStore((s) => s.role)
  const clearAuth = useAuthStore((s) => s.clearAuth)
  const { payments, summary, loading, error, statusFilter, setStatusFilter, refetch } =
    usePayments()

  const showExport = canExportPdf(role)

  function handleLogout() {
    clearAuth()
    navigate('/login', { replace: true })
  }

  function handleExportPdf() {
    if (!summary || !canExportPdf(role)) return

    exportPaymentsPdf({
      payments,
      summary,
      statusFilter,
      exportedBy: role === 'operation' ? 'Operation Team' : String(role),
    })
  }

  return (
    <div className="dashboard-page">
      <header className="dashboard-header">
        <div>
          <p className="eyebrow">Internal Dashboard</p>
          <h1>Payment Monitor</h1>
        </div>
        <div className="header-actions">
          <span className="role-badge">{role?.toUpperCase()}</span>
          {showExport && (
            <button
              type="button"
              className="primary-btn export-btn"
              onClick={handleExportPdf}
              disabled={loading || payments.length === 0}
            >
              Export PDF
            </button>
          )}
          <button type="button" className="ghost-btn" onClick={() => void refetch()}>
            Refresh
          </button>
          <button type="button" className="ghost-btn" onClick={handleLogout}>
            Logout
          </button>
        </div>
      </header>

      <main className="dashboard-main">
        <PaymentSummaryWidget summary={summary} loading={loading} />

        <section className="payments-section">
          <div className="section-header">
            <h2>Payments</h2>
            <StatusFilter value={statusFilter} onChange={setStatusFilter} />
          </div>

          {error && <p className="form-error">{error}</p>}
          <PaymentTable payments={payments} loading={loading} />
        </section>
      </main>
    </div>
  )
}
