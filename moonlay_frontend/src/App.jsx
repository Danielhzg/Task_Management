import { useEffect, useState } from 'react'
import './App.css'

const API_BASE_URL = 'http://localhost:8080/api'

function App() {
  const [token, setToken] = useState(() => localStorage.getItem('token') || '')
  const [user, setUser] = useState(() => {
    const saved = localStorage.getItem('user')
    return saved ? JSON.parse(saved) : null
  })

  const handleLoginSuccess = (data) => {
    setToken(data.token)
    setUser(data.user)
    localStorage.setItem('token', data.token)
    localStorage.setItem('user', JSON.stringify(data.user))
  }

  const handleLogout = () => {
    setToken('')
    setUser(null)
    localStorage.removeItem('token')
    localStorage.removeItem('user')
  }

  return (
    <div className="app-root">
      {token ? (
        <>
          <header className="app-header">
            <h1>Task Manager</h1>
            {user && (
              <div className="header-user">
                <span>{user.name}</span>
                <button className="btn-outline" onClick={handleLogout}>
                  Logout
                </button>
              </div>
            )}
          </header>

          <main className="app-main">
            <TaskPage token={token} user={user} />
          </main>
        </>
      ) : (
        <main className="auth-main">
          <div className="center-wrapper">
            <AuthForm onAuthSuccess={handleLoginSuccess} />
          </div>
        </main>
      )}
    </div>
  )
}

function AuthForm({ onAuthSuccess }) {
  const [mode, setMode] = useState('login')
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [info, setInfo] = useState('')

  const handleSubmit = async (e) => {
    e.preventDefault()
    setError('')
    setInfo('')
    setLoading(true)
    try {
      const endpoint = mode === 'login' ? '/auth/login' : '/auth/register'
      const payload =
        mode === 'login'
          ? { email, password }
          : { name, email, password }

      const res = await fetch(`${API_BASE_URL}${endpoint}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify(payload),
      })

      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.error || (mode === 'login' ? 'Login gagal' : 'Registrasi gagal'))
      }

      const data = await res.json()
      if (mode === 'login') {
        onAuthSuccess(data)
      } else {
        setInfo('Registrasi berhasil. Silakan login dengan email dan password yang baru dibuat.')
        setPassword('')
        setMode('login')
      }
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card login-card">
      <h2>{mode === 'login' ? 'Login' : 'Register'}</h2>
      {mode === 'login' ? (
        <p className="muted">Masuk dengan akun yang sudah terdaftar.</p>
      ) : (
        <p className="muted">Buat akun baru untuk menggunakan Task Manager.</p>
      )}
      {error && <div className="alert error">{error}</div>}
      {info && !error && <div className="alert success">{info}</div>}
      <form onSubmit={handleSubmit} className="form">
        {mode === 'register' && (
          <label className="field">
            <span>Nama</span>
            <input
              type="text"
              value={name}
              onChange={(e) => setName(e.target.value)}
              required={mode === 'register'}
            />
          </label>
        )}
        <label className="field">
          <span>Email</span>
          <input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </label>
        <label className="field">
          <span>Password</span>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
        </label>
        <div className="form-actions">
          <button
            type="button"
            className="btn-outline"
            disabled={loading}
            onClick={() => {
              setError('')
              setMode((prev) => (prev === 'login' ? 'register' : 'login'))
            }}
          >
            {mode === 'login' ? 'Buat akun baru' : 'Sudah punya akun? Login'}
          </button>
          <button className="btn-primary" type="submit" disabled={loading}>
            {loading ? 'Memproses...' : mode === 'login' ? 'Masuk' : 'Daftar'}
          </button>
        </div>
      </form>
    </div>
  )
}

function TaskPage({ token, user }) {
  const [tasks, setTasks] = useState([])
  const [users, setUsers] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [editingTask, setEditingTask] = useState(null)

  const authHeaders = {
    Authorization: `Bearer ${token}`,
    'Content-Type': 'application/json',
  }

  const fetchAll = async () => {
    setLoading(true)
    setError('')
    try {
      const [taskRes, userRes] = await Promise.all([
        fetch(`${API_BASE_URL}/tasks`, { headers: { Authorization: authHeaders.Authorization } }),
        fetch(`${API_BASE_URL}/users`, { headers: { Authorization: authHeaders.Authorization } }),
      ])

      if (!taskRes.ok || !userRes.ok) {
        throw new Error('Gagal mengambil data')
      }

      const [taskData, userData] = await Promise.all([taskRes.json(), userRes.json()])
      setTasks(taskData)
      setUsers(userData)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    fetchAll()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const handleSubmitTask = async (payload, existingTask) => {
    const isEdit = !!existingTask
    const url = isEdit
      ? `${API_BASE_URL}/tasks/${existingTask.id}`
      : `${API_BASE_URL}/tasks`
    const method = isEdit ? 'PUT' : 'POST'

    const res = await fetch(url, {
      method,
      headers: authHeaders,
      body: JSON.stringify(payload),
    })

    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      throw new Error(body.error || 'Gagal menyimpan task')
    }

    await fetchAll()
    setEditingTask(null)
  }

  const handleDeleteTask = async (taskId) => {
    if (!window.confirm('Yakin ingin menghapus task ini?')) return
    const res = await fetch(`${API_BASE_URL}/tasks/${taskId}`, {
      method: 'DELETE',
      headers: { Authorization: authHeaders.Authorization },
    })
    if (!res.ok) {
      const body = await res.json().catch(() => ({}))
      alert(body.error || 'Gagal menghapus task')
      return
    }
    setTasks((prev) => prev.filter((t) => t.id !== taskId))
  }

  const handleStatusChange = async (task, newStatus) => {
    const payload = {
      title: task.title,
      description: task.description,
      status: newStatus,
      deadline: task.deadline,
      assignee_id: task.assignee_id || (task.assignee && task.assignee.id),
    }
    try {
      await handleSubmitTask(payload, task)
    } catch (err) {
      alert(err.message)
    }
  }

  return (
    <>
      <div className="task-layout">
        <section className="task-list-section">
          <div className="section-header">
            <h2>Daftar Task</h2>
            <button
              className="btn-primary"
              onClick={() =>
                setEditingTask({
                  id: null,
                  title: '',
                  description: '',
                  status: 'TODO',
                  deadline: new Date().toISOString().slice(0, 10),
                  assignee_id: '',
                })
              }
            >
              + Task Baru
            </button>
          </div>

          {loading && <div className="muted">Memuat data...</div>}
          {error && <div className="alert error">{error}</div>}

          {!loading && !error && tasks.length === 0 && (
            <div className="muted">Belum ada task. Tambahkan task pertama Anda.</div>
          )}

          <div className="task-table">
            <div className="task-table-header">
              <span>Judul</span>
              <span>Deskripsi</span>
              <span>Status</span>
              <span>Deadline</span>
              <span>Assignee</span>
              <span>Aksi</span>
            </div>
            {tasks.map((task) => (
              <div key={task.id} className="task-row">
                <div className="task-title-cell">
                  <strong>{task.title}</strong>
                </div>
                <div className="task-desc-cell">
                  {task.description || <span className="muted small">-</span>}
                </div>
                <div>{task.status}</div>
                <div>{new Date(task.deadline).toLocaleDateString()}</div>
                <div>{task.assignee?.name || '-'}</div>
                <div className="task-actions">
                  <button className="btn-small" onClick={() => setEditingTask(task)}>
                    Edit
                  </button>
                  <button
                    className="btn-small danger"
                    onClick={() => handleDeleteTask(task.id)}
                  >
                    Hapus
                  </button>
                </div>
              </div>
            ))}
          </div>
        </section>

      </div>

      {editingTask && (
        <div className="modal-backdrop" onClick={() => setEditingTask(null)}>
          <div
            className="modal"
            onClick={(e) => {
              e.stopPropagation()
            }}
          >
            <h2>{editingTask.id ? 'Edit Task' : 'Task Baru'}</h2>
            <TaskForm
              key={editingTask.id || 'new'}
              task={editingTask}
              users={users}
              onCancel={() => setEditingTask(null)}
              onSubmit={async (payload) => {
                try {
                  await handleSubmitTask(payload, editingTask && editingTask.id ? editingTask : null)
                } catch (err) {
                  alert(err.message)
                }
              }}
            />
          </div>
        </div>
      )}

      <ChatPanel token={token} currentUser={user} />
    </>
  )
}

function TaskForm({ task, users, onCancel, onSubmit }) {
  const [title, setTitle] = useState(task?.title || '')
  const [description, setDescription] = useState(task?.description || '')
  const [status, setStatus] = useState(task?.status || 'TODO')
  const [deadline, setDeadline] = useState(
    task?.deadline ? task.deadline.slice(0, 10) : new Date().toISOString().slice(0, 10),
  )
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e) => {
    e.preventDefault()
    setSubmitting(true)
    try {
      await onSubmit({
        title,
        description,
        status,
        deadline: new Date(deadline).toISOString(),
      })
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <form className="form" onSubmit={handleSubmit}>
      <label className="field">
        <span>Judul</span>
        <input
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
          required
        />
      </label>
      <label className="field">
        <span>Deskripsi</span>
        <textarea
          rows={3}
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </label>
      <label className="field">
        <span>Status</span>
        <select value={status} onChange={(e) => setStatus(e.target.value)}>
          <option value="TODO">Todo</option>
          <option value="IN_PROGRESS">In Progress</option>
          <option value="DONE">Done</option>
        </select>
      </label>
      <label className="field">
        <span>Deadline</span>
        <input
          type="date"
          value={deadline}
          onChange={(e) => setDeadline(e.target.value)}
          required
        />
      </label>
      <div className="form-actions">
        {onCancel && (
          <button
            type="button"
            className="btn-outline"
            onClick={onCancel}
            disabled={submitting}
          >
            Batal
          </button>
        )}
        <button className="btn-primary" type="submit" disabled={submitting}>
          {submitting ? 'Menyimpan...' : 'Simpan'}
        </button>
      </div>
    </form>
  )
}

function ChatPanel({ token }) {
  const [question, setQuestion] = useState('')
  const [answer, setAnswer] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [open, setOpen] = useState(false)

  const handleAsk = async (e) => {
    e.preventDefault()
    if (!question.trim()) return
    setLoading(true)
    setError('')
    setAnswer('')
    try {
      const res = await fetch(`${API_BASE_URL}/chat`, {
        method: 'POST',
        headers: {
          Authorization: `Bearer ${token}`,
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({ question }),
      })
      if (!res.ok) {
        const body = await res.json().catch(() => ({}))
        throw new Error(body.error || 'Gagal memanggil chatbot')
      }
      const data = await res.json()
      setAnswer(data.answer)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <button
        type="button"
        className="chat-toggle"
        onClick={() => setOpen((prev) => !prev)}
        title="AI Chatbot"
      >
        AI
      </button>

      {open && (
        <section className="chat-section">
          <div className="chat-header-row">
            <h2>AI Chatbot</h2>
            <button
              type="button"
              className="chat-close-btn"
              onClick={() => setOpen(false)}
            >
              ×
            </button>
          </div>
          <p className="muted small">
            Tanyakan hal seputar task, misalnya: &quot;Tampilkan semua task yang statusnya belum
            selesai&quot;.
          </p>
          <form className="form" onSubmit={handleAsk}>
            <label className="field">
              <span>Pertanyaan</span>
              <textarea
                rows={2}
                value={question}
                onChange={(e) => setQuestion(e.target.value)}
                placeholder="Ketik pertanyaan Anda..."
              />
            </label>
            <div className="form-actions">
              <button className="btn-primary" type="submit" disabled={loading}>
                {loading ? 'Meminta jawaban...' : 'Tanyakan ke AI'}
              </button>
            </div>
          </form>
          {error && <div className="alert error">{error}</div>}
          {answer && (
            <div className="chat-answer">
              <strong>Jawaban:</strong>
              <p>{answer}</p>
            </div>
          )}
        </section>
      )}
    </>
  )
}

export default App
