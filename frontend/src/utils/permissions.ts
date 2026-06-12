import type { components } from '../api/schema'

type Role = components['schemas']['LoginResponse']['role']

export function canExportPdf(role: Role | null): boolean {
  return role === 'operation'
}
