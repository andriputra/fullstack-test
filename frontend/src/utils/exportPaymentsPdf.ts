import jsPDF from 'jspdf'
import autoTable from 'jspdf-autotable'
import type { components } from '../api/schema'
import { formatCurrency, formatDate, statusLabel } from './format'

type Payment = components['schemas']['Payment']
type PaymentSummary = components['schemas']['PaymentSummary']

interface ExportPaymentsPdfOptions {
  payments: Payment[]
  summary: PaymentSummary
  statusFilter: string
  exportedBy: string
}

export function exportPaymentsPdf({
  payments,
  summary,
  statusFilter,
  exportedBy,
}: ExportPaymentsPdfOptions): void {
  const doc = new jsPDF({ orientation: 'landscape' })
  const generatedAt = new Intl.DateTimeFormat('id-ID', {
    dateStyle: 'full',
    timeStyle: 'medium',
  }).format(new Date())

  doc.setFontSize(18)
  doc.text('Payment Dashboard Report', 14, 18)

  doc.setFontSize(10)
  doc.text(`Exported by: ${exportedBy}`, 14, 26)
  doc.text(`Generated at: ${generatedAt}`, 14, 32)
  doc.text(`Filter: ${statusFilter === 'all' ? 'All statuses' : statusLabel(statusFilter)}`, 14, 38)
  doc.text(
    `Summary — Total: ${summary.total} | Completed: ${summary.completed} | Processing: ${summary.processing} | Failed: ${summary.failed}`,
    14,
    44,
  )

  autoTable(doc, {
    startY: 50,
    head: [['Payment ID', 'Merchant Name', 'Date', 'Amount', 'Status']],
    body: payments.map((payment) => [
      payment.id,
      payment.merchant_name,
      formatDate(payment.date),
      formatCurrency(payment.amount),
      statusLabel(payment.status),
    ]),
    styles: { fontSize: 9, cellPadding: 3 },
    headStyles: { fillColor: [13, 148, 136] },
  })

  const datePart = new Date().toISOString().slice(0, 10)
  doc.save(`payments-report-${datePart}.pdf`)
}
