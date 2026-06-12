import createClient from 'openapi-fetch'
import type { paths } from './schema'

const baseUrl = import.meta.env.VITE_API_BASE_URL || ''

export const apiClient = createClient<paths>({ baseUrl })

export function setAuthToken(token: string | null) {
  if (token) {
    apiClient.use({
      onRequest({ request }) {
        request.headers.set('Authorization', `Bearer ${token}`)
        return request
      },
    })
  }
}
