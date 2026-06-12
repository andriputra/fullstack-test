import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { PaymentSummaryWidget } from './PaymentSummary'

describe('PaymentSummaryWidget', () => {
  it('renders summary counts', () => {
    render(
      <PaymentSummaryWidget
        loading={false}
        summary={{ total: 50, completed: 40, processing: 5, failed: 5 }}
      />,
    )

    expect(screen.getByText('Total Payments').nextElementSibling).toHaveTextContent('50')
    expect(screen.getByText('Completed').nextElementSibling).toHaveTextContent('40')
    expect(screen.getByText('Processing').nextElementSibling).toHaveTextContent('5')
    expect(screen.getByText('Failed').nextElementSibling).toHaveTextContent('5')
  })

  it('renders skeleton state while loading', () => {
    const { container } = render(<PaymentSummaryWidget loading summary={null} />)
    expect(container.querySelectorAll('.skeleton').length).toBe(4)
  })
})
