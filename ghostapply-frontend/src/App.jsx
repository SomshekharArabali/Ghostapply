import { useState, useCallback } from 'react'
import { BrowserRouter, Routes, Route } from 'react-router-dom'
import Layout from './components/Layout.jsx'
import Dashboard from './pages/Dashboard.jsx'
import Jobs from './pages/Jobs.jsx'
import Applications from './pages/Applications.jsx'
import Sources from './pages/Sources.jsx'
import Profile from './pages/Profile.jsx'
import { useSSE } from './hooks/useSSE.js'
import { useJobs } from './hooks/useJobs.js'

export default function App() {
  const { jobs, loading, prependJob, updateJob } = useJobs()
  const [sources, setSources]   = useState([])
  const [crawlStatus, setCrawlStatus] = useState(null)
  const [toasts, setToasts] = useState([])

  function addToast(msg, type = 'info') {
    const id = Date.now()
    setToasts(t => [...t, { id, msg, type }])
    setTimeout(() => setToasts(t => t.filter(x => x.id !== id)), 5000)
  }

  useSSE(useCallback((msg) => {
    switch (msg.type) {
      case 'new_job':
        prependJob(msg.data)
        addToast(`New: ${msg.data.title} @ ${msg.data.company}`, 'new')
        break
      case 'updated_job':
        updateJob(msg.data)
        break
      case 'crawl_progress':
        if (msg.data.status === 'started') {
          setCrawlStatus(msg.data.source_name)
        } else if (msg.data.status === 'done' || msg.data.status === 'error') {
          setCrawlStatus(null)
        }
        break
      case 'crawl_done':
        setCrawlStatus(null)
        if (msg.data.new > 0) {
          addToast(`${msg.data.source_name}: ${msg.data.new} new jobs`, 'success')
        }
        break
      case 'applied':
        updateJob({ ...msg.data, status: msg.data.status === 'submitted' ? 'applied' : 'apply_failed' })
        addToast(
          msg.data.status === 'submitted' ? `Applied to ${msg.data.job_id}` : `Apply failed: ${msg.data.job_id}`,
          msg.data.status === 'submitted' ? 'success' : 'error'
        )
        break
      case 'analysis_ready':
        addToast('Analysis ready', 'info')
        break
    }
  }, [prependJob, updateJob]))

  function handleJobUpdate(updatedJob) {
    updateJob(updatedJob)
  }

  return (
    <BrowserRouter>
      <Layout crawlStatus={crawlStatus}>
        <Routes>
          <Route path="/"             element={<Dashboard jobs={jobs} applications={[]} sources={sources} />} />
          <Route path="/jobs"         element={<Jobs jobs={jobs} onJobUpdate={handleJobUpdate} />} />
          <Route path="/applications" element={<Applications jobs={jobs} />} />
          <Route path="/sources"      element={<Sources onSourcesChange={setSources} />} />
          <Route path="/profile"      element={<Profile />} />
        </Routes>
      </Layout>

      {/* Toast notifications */}
      <div style={{
        position: 'fixed', bottom: 20, right: 20,
        display: 'flex', flexDirection: 'column', gap: 8,
        zIndex: 1000, maxWidth: 360,
      }}>
        {toasts.map(t => (
          <div
            key={t.id}
            className="animate-in"
            style={{
              padding: '11px 16px',
              borderRadius: 10,
              fontSize: '0.85rem',
              background: t.type === 'new' ? 'var(--bg3)' : t.type === 'success' ? 'rgba(34,197,94,0.15)' : t.type === 'error' ? 'rgba(239,68,68,0.15)' : 'var(--bg3)',
              border: `1px solid ${t.type === 'success' ? 'rgba(34,197,94,0.3)' : t.type === 'error' ? 'rgba(239,68,68,0.3)' : 'var(--border)'}`,
              color: 'var(--text)',
              boxShadow: '0 4px 20px rgba(0,0,0,0.4)',
            }}
          >
            {t.type === 'new' && <span style={{ color: 'var(--green)', marginRight: 6 }}>●</span>}
            {t.msg}
          </div>
        ))}
      </div>
    </BrowserRouter>
  )
}
