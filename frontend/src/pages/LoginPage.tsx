import { useState, type FormEvent } from 'react'
import { Navigate, useNavigate } from 'react-router-dom'
import { apiClient } from '../api/client'
import { useAuthStore } from '../store/authStore'

export function LoginPage() {
  const navigate = useNavigate()
  const token = useAuthStore((s) => s.token)
  const setAuth = useAuthStore((s) => s.setAuth)

  const [email, setEmail] = useState('cs@durianpay.id')
  const [password, setPassword] = useState('password123')
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(false)

  if (token) {
    return <Navigate to="/dashboard" replace />
  }

  async function handleSubmit(event: FormEvent) {
    event.preventDefault()
    setError(null)
    setLoading(true)

    const { data, error: apiError, response } = await apiClient.POST('/dashboard/v1/auth/login', {
      body: { email, password },
    })

    if (apiError || !response.ok || !data) {
      const message =
        typeof apiError === 'object' && apiError && 'error' in apiError
          ? String((apiError as { error: string }).error)
          : 'Login failed. Please check your credentials.'
      setError(message)
      setLoading(false)
      return
    }

    setAuth(data.token, data.role)
    navigate('/dashboard', { replace: true })
  }

  return (
    <div className="login-page">
      <div className="login-card">
        <div className="login-header">
          <p className="eyebrow">Durianpay Internal</p>
          <h1>Payment Dashboard</h1>
          <p className="subtitle">Sign in to monitor incoming payments</p>
        </div>

        <form className="login-form" onSubmit={handleSubmit}>
          <label>
            Email
            <input
              type="email"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@durianpay.id"
              required
              autoComplete="email"
            />
          </label>

          <label>
            Password
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="Enter your password"
              required
              autoComplete="current-password"
            />
          </label>

          {error && <p className="form-error">{error}</p>}

          <button type="submit" className="primary-btn" disabled={loading}>
            {loading ? 'Signing in...' : 'Sign in'}
          </button>
        </form>

        <div className="demo-credentials">
          <p>Demo accounts:</p>
          <ul>
            <li>cs@durianpay.id / password123 (CS)</li>
            <li>ops@durianpay.id / password123 (Operation)</li>
          </ul>
        </div>
      </div>
    </div>
  )
}
