import { createContext, useContext, useEffect, useState, ReactNode } from 'react'
import {
  AuthUser,
  Permissions,
  clearAuth,
  fetchMe,
  getStoredUser,
  getToken,
  login as apiLogin,
  saveAuth,
} from '../api/auth'

interface AuthContextType {
  user: AuthUser | null
  permissions: Permissions | null
  loading: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => void
}

const AuthContext = createContext<AuthContextType | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [user, setUser] = useState<AuthUser | null>(getStoredUser())
  const [permissions, setPermissions] = useState<Permissions | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    if (!getToken()) {
      setLoading(false)
      return
    }
    fetchMe()
      .then(({ user, permissions }) => {
        setUser(user)
        setPermissions(permissions)
      })
      .catch(() => {
        clearAuth()
        setUser(null)
      })
      .finally(() => setLoading(false))
  }, [])

  async function login(email: string, password: string) {
    const resp = await apiLogin(email, password)
    saveAuth(resp.token, resp.user)
    const me = await fetchMe()
    setUser(me.user)
    setPermissions(me.permissions)
  }

  function logout() {
    clearAuth()
    setUser(null)
    setPermissions(null)
  }

  return (
    <AuthContext.Provider value={{ user, permissions, loading, login, logout }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const ctx = useContext(AuthContext)
  if (!ctx) throw new Error('useAuth must be used within AuthProvider')
  return ctx
}
