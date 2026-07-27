import { useEffect, useState } from 'react'
import {
  createUser,
  deleteUser,
  fetchDepartments,
  fetchUsers,
  Department,
  OrgUser,
  Role,
  ROLE_DESC,
  ROLE_LABELS,
} from '../api/auth'
import { useAuth } from '../context/AuthContext'

export default function UserManagement() {
  const { user, permissions } = useAuth()
  const [departments, setDepartments] = useState<Department[]>([])
  const [users, setUsers] = useState<OrgUser[]>([])
  const [filterDept, setFilterDept] = useState<number | ''>('')
  const [showForm, setShowForm] = useState(false)
  const [error, setError] = useState('')
  const [form, setForm] = useState({
    email: '',
    full_name: '',
    password: '',
    role: 'viewer' as Role,
    department_id: 0,
  })

  async function load() {
    const [depts, usrs] = await Promise.all([
      fetchDepartments(),
      fetchUsers(filterDept ? Number(filterDept) : undefined),
    ])
    setDepartments(depts)
    setUsers(usrs)
  }

  useEffect(() => { load().catch(console.error) }, [filterDept])

  if (!permissions?.can_add && !permissions?.can_delete) {
    return null
  }

  async function handleCreate(e: React.FormEvent) {
    e.preventDefault()
    setError('')
    try {
      await createUser(form)
      setShowForm(false)
      setForm({ email: '', full_name: '', password: '', role: 'viewer', department_id: user?.department_id || 1 })
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed')
    }
  }

  async function handleDelete(id: number) {
    if (!confirm('Deactivate this user?')) return
    try {
      await deleteUser(id)
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Delete failed')
    }
  }

  const canAdd = permissions?.can_add
  const canDelete = permissions?.can_delete

  return (
    <section className="card user-mgmt-card">
      <div className="card-head">
        <h3>Team Management</h3>
        {canAdd && (
          <button className="btn-sm" onClick={() => setShowForm(!showForm)}>
            {showForm ? 'Cancel' : '+ Add User'}
          </button>
        )}
      </div>

      {user?.role === 'admin' && (
        <div className="filter-row">
          <label>Filter by department:</label>
          <select value={filterDept} onChange={(e) => setFilterDept(e.target.value ? Number(e.target.value) : '')}>
            <option value="">All departments</option>
            {departments.map((d) => (
              <option key={d.id} value={d.id}>{d.name} ({d.user_count} users)</option>
            ))}
          </select>
        </div>
      )}

      {error && <div className="alert alert-error">{error}</div>}

      {showForm && canAdd && (
        <form className="user-form" onSubmit={handleCreate}>
          <div className="form-grid">
            <input placeholder="Full name" value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} required />
            <input type="email" placeholder="Email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required />
            <input type="password" placeholder="Password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} required />
            <select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value as Role })}>
              {user?.role === 'admin' && <option value="admin">Admin</option>}
              {user?.role === 'admin' && <option value="editor">Editor</option>}
              <option value="viewer">Viewer</option>
            </select>
            <select
              value={form.department_id}
              onChange={(e) => setForm({ ...form, department_id: Number(e.target.value) })}
              disabled={user?.role === 'editor'}
              required
            >
              <option value={0} disabled>Select department</option>
              {departments.map((d) => (
                <option key={d.id} value={d.id}>{d.name}</option>
              ))}
            </select>
          </div>
          <p className="role-hint">{ROLE_DESC[form.role]}</p>
          <button type="submit" className="btn-primary sm">Create User</button>
        </form>
      )}

      <div className="user-table-wrap">
        <table>
          <thead>
            <tr>
              <th>Name</th>
              <th>Email</th>
              <th>Department</th>
              <th>Role</th>
              {canDelete && <th></th>}
            </tr>
          </thead>
          <tbody>
            {users.map((u) => (
              <tr key={u.id}>
                <td>{u.full_name}</td>
                <td>{u.email}</td>
                <td>{u.department_name || '—'}</td>
                <td><span className={`role-tag ${u.role}`}>{ROLE_LABELS[u.role]}</span></td>
                {canDelete && (
                  <td>
                    {u.id !== user?.id && (
                      <button className="btn-danger-sm" onClick={() => handleDelete(u.id)}>Remove</button>
                    )}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  )
}
