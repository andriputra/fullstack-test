import type { components } from '../api/schema'

type PaymentStatus = components['schemas']['Payment']['status']

interface StatusFilterProps {
  value: PaymentStatus | 'all'
  onChange: (value: PaymentStatus | 'all') => void
}

const options: { value: PaymentStatus | 'all'; label: string }[] = [
  { value: 'all', label: 'All' },
  { value: 'completed', label: 'Completed' },
  { value: 'processing', label: 'Processing' },
  { value: 'failed', label: 'Failed' },
]

export function StatusFilter({ value, onChange }: StatusFilterProps) {
  return (
    <div className="status-filter" role="group" aria-label="Filter by status">
      {options.map((option) => (
        <button
          key={option.value}
          type="button"
          className={value === option.value ? 'filter-btn active' : 'filter-btn'}
          onClick={() => onChange(option.value)}
        >
          {option.label}
        </button>
      ))}
    </div>
  )
}
