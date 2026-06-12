import type { components } from '../api/schema'
import { formatCurrency, formatDate, statusLabel } from '../utils/format'

type Payment = components['schemas']['Payment']

interface PaymentTableProps {
  payments: Payment[]
  loading: boolean
}

export function PaymentTable({ payments, loading }: PaymentTableProps) {
  if (loading) {
    return <div className="table-loading">Loading payments...</div>
  }

  if (payments.length === 0) {
    return <div className="table-empty">No payments found for the selected filter.</div>
  }

  return (
    <div className="table-wrapper">
      <table className="payment-table">
        <thead>
          <tr>
            <th>Payment ID</th>
            <th>Merchant Name</th>
            <th>Date</th>
            <th>Amount</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {payments.map((payment) => (
            <tr key={payment.id}>
              <td className="mono">{payment.id}</td>
              <td>{payment.merchant_name}</td>
              <td>{formatDate(payment.date)}</td>
              <td>{formatCurrency(payment.amount)}</td>
              <td>
                <span className={`status-badge status-${payment.status}`}>
                  {statusLabel(payment.status)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
