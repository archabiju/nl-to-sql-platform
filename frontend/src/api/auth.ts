export type Role = 'admin' | 'editor' | 'viewer'

export interface AuthUser {
  id: number
  org_id: number
  department_id?: number
  department_name?: string
  email: string
  full_name: string
  role: Role
  org_name?: string
}

export interface Permissions {
  can_view: boolean
  can_add: boolean
  can_delete: boolean
  can_query: boolean
}

export interface LoginResponse {
  token: string
  user: AuthUser
}

export interface Department {
  id: number
  org_id: number
  name: string
  description?: string
  user_count?: number
}

export interface OrgUser {
  id: number
  org_id: number
  department_id?: number
  department_name?: string
  email: string
  full_name: string
  role: Role
  is_active: boolean
}

const TOKEN_KEY = 'insight_sql_token'
const USER_KEY = 'insight_sql_user'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function getStoredUser(): AuthUser | null {
  const raw = localStorage.getItem(USER_KEY)
  return raw ? JSON.parse(raw) : null
}

export function saveAuth(token: string, user: AuthUser) {
  localStorage.setItem(TOKEN_KEY, token)
  localStorage.setItem(USER_KEY, JSON.stringify(user))
}

export function clearAuth() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_KEY)
}

export async function login(email: string, password: string): Promise<LoginResponse> {
  const res = await fetch('/api/v1/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'Login failed')
  return data
}

export async function fetchMe(): Promise<{ user: AuthUser; permissions: Permissions }> {
  const res = await authFetch('/api/v1/auth/me')
  return res.json()
}

export async function fetchDepartments(): Promise<Department[]> {
  const res = await authFetch('/api/v1/departments')
  const data = await res.json()
  return data.departments || []
}

export async function fetchUsers(departmentId?: number): Promise<OrgUser[]> {
  const q = departmentId ? `?department_id=${departmentId}` : ''
  const res = await authFetch(`/api/v1/users${q}`)
  const data = await res.json()
  return data.users || []
}

export async function createUser(body: {
  email: string
  full_name: string
  password: string
  role: Role
  department_id: number
}): Promise<OrgUser> {
  const res = await authFetch('/api/v1/users', {
    method: 'POST',
    body: JSON.stringify(body),
  })
  const data = await res.json()
  if (!res.ok) throw new Error(data.error || 'Failed to create user')
  return data
}

export async function deleteUser(userId: number): Promise<void> {
  const res = await authFetch(`/api/v1/users/${userId}`, { method: 'DELETE' })
  if (!res.ok) {
    const data = await res.json()
    throw new Error(data.error || 'Failed to delete user')
  }
}

export async function authFetch(path: string, options: RequestInit = {}): Promise<Response> {
  const token = getToken()
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string>),
  }
  if (token) headers['Authorization'] = `Bearer ${token}`

  const res = await fetch(path, { ...options, headers })
  if (res.status === 401) {
    clearAuth()
    window.location.reload()
  }
  return res
}

export const DEMO_USERS = [
  { email: 'admin@acme.com', role: 'Admin — all departments', password: 'password123' },
  { email: 'manager.sales@acme.com', role: 'Editor — Sales (add + query)', password: 'password123' },
  { email: 'viewer.sales@acme.com', role: 'Viewer — Sales (view only)', password: 'password123' },
]

export const ROLE_LABELS: Record<Role, string> = {
  admin: 'Admin',
  editor: 'Editor',
  viewer: 'Viewer',
}

export const ROLE_DESC: Record<Role, string> = {
  admin: 'Add, delete, view — all departments',
  editor: 'Add users, run queries — own department',
  viewer: 'View only — own department',
}
