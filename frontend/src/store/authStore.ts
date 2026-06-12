import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import type { components } from '../api/schema'

type Role = components['schemas']['LoginResponse']['role']

interface AuthState {
  token: string | null
  role: Role | null
  setAuth: (token: string, role: Role) => void
  clearAuth: () => void
  isAuthenticated: () => boolean
}

export const useAuthStore = create<AuthState>()(
  persist(
    (set, get) => ({
      token: null,
      role: null,
      setAuth: (token, role) => set({ token, role }),
      clearAuth: () => set({ token: null, role: null }),
      isAuthenticated: () => Boolean(get().token),
    }),
    {
      name: 'payment-dashboard-auth',
    },
  ),
)
