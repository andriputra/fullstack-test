import { useCallback, useEffect, useState } from 'react'
import { apiClient } from '../api/client'
import type { components } from '../api/schema'
import { useAuthStore } from '../store/authStore'

type Payment = components['schemas']['Payment']
type PaymentSummary = components['schemas']['PaymentSummary']
type PaymentStatus = Payment['status']

interface UsePaymentsResult {
  payments: Payment[]
  summary: PaymentSummary | null
  loading: boolean
  error: string | null
  statusFilter: PaymentStatus | 'all'
  setStatusFilter: (status: PaymentStatus | 'all') => void
  refetch: () => Promise<void>
}

const emptySummary: PaymentSummary = {
  total: 0,
  completed: 0,
  processing: 0,
  failed: 0,
}

export function usePayments(): UsePaymentsResult {
  const token = useAuthStore((s) => s.token)
  const [payments, setPayments] = useState<Payment[]>([])
  const [summary, setSummary] = useState<PaymentSummary | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [statusFilter, setStatusFilter] = useState<PaymentStatus | 'all'>('all')

  const fetchPayments = useCallback(async () => {
    if (!token) return

    setLoading(true)
    setError(null)

    const query = statusFilter === 'all' ? {} : { status: statusFilter }
    const { data, error: apiError, response } = await apiClient.GET('/dashboard/v1/payments', {
      params: { query },
      headers: { Authorization: `Bearer ${token}` },
    })

    if (apiError || !response.ok) {
      const message =
        typeof apiError === 'object' && apiError && 'error' in apiError
          ? String((apiError as { error: string }).error)
          : 'Failed to load payments'
      setError(message)
      setPayments([])
      setSummary(emptySummary)
    } else if (data) {
      setPayments(data.payments)
      setSummary(data.summary)
    }

    setLoading(false)
  }, [token, statusFilter])

  useEffect(() => {
    void fetchPayments()
  }, [fetchPayments])

  return {
    payments,
    summary,
    loading,
    error,
    statusFilter,
    setStatusFilter,
    refetch: fetchPayments,
  }
}
