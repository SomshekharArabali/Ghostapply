import { useState, useEffect } from 'react'
import { Send, ExternalLink, CheckCircle, XCircle, Clock } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'
import { api } from '../lib/api.js'

function StatusIcon({ status }) {
  if (status === 'submitted') return <CheckCircle size={16} color="var(--green)" />
  if (status === 'failed')    return <XCircle size={16} color="var(--red)" />
  return <Clock size={16} color="var(--amber)" />
}

export default function Applications({ jobs }) {
  const [apps, setApps] = useState([])
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.listApplications()
      .then(data => setApps(data || []))
      .finally(() => setLoading(false))
  }, [])

  const enriched = apps.map(app => ({
    ...app,
    job: jobs.find(j => j.id === app.job_id),
  }))

  const submitted = enriched.filter(a => a.status === 'submitted').length
  const pending   = enriched.filter(a => a.status === 'pending').length
  const failed    = enriched.filter(a => a.status === 'failed').length

  return (
    <div style={{ padding: '32px 36px', maxWidth: 960, margin: '0 auto' }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: '1.75rem', marginBottom: 4 }}>Applications</h1>
        <p style={{ color: 'var(--text2)', fontSize: '0.9rem' }}>
          {submitted} submitted · {pending} pending · {failed} failed
        </p>
      </div>

      {loading && <div className="empty-state"><div className="spinner" /></div>}

      {!loading && enriched.length === 0 && (
        <div className="empty-state">
          <Send size={36} />
          <p>No applications yet. Find a job and hit Apply.</p>
        </div>
      )}

      {enriched.map(app => (
        <div key={app.job_id} className="card animate-in" style={{ marginBottom: 10 }}>
          <div style={{ display: 'flex', alignItems: 'flex-start', gap: 12 }}>
            <StatusIcon status={app.status} />
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ fontWeight: 600, fontSize: '0.9rem' }}>
                {app.job?.title || app.job_id}
              </div>
              <div style={{ fontSize: '0.8rem', color: 'var(--text2)', marginTop: 2 }}>
                {app.job?.company} · {app.source_id}
              </div>
              {app.applied_at && (
                <div style={{ fontSize: '0.75rem', color: 'var(--text3)', marginTop: 4 }}>
                  Applied {formatDistanceToNow(new Date(app.applied_at), { addSuffix: true })}
                </div>
              )}
              {app.error_msg && (
                <div style={{
                  marginTop: 8, padding: '8px 12px',
                  background: 'var(--red-bg)', borderRadius: 8,
                  fontSize: '0.8rem', color: 'var(--red)',
                }}>
                  {app.error_msg}
                </div>
              )}
              {app.cover_letter && (
                <details style={{ marginTop: 10 }}>
                  <summary style={{ fontSize: '0.8rem', color: 'var(--text3)', cursor: 'pointer' }}>
                    View cover letter sent
                  </summary>
                  <pre style={{
                    marginTop: 8, padding: '10px 12px',
                    background: 'var(--bg3)', borderRadius: 8,
                    fontSize: '0.78rem', color: 'var(--text2)',
                    whiteSpace: 'pre-wrap', lineHeight: 1.7,
                    fontFamily: 'var(--font-body)',
                  }}>
                    {app.cover_letter}
                  </pre>
                </details>
              )}
            </div>

            <div style={{ display: 'flex', gap: 6, flexShrink: 0 }}>
              {app.stream_url && (
                <a href={app.stream_url} target="_blank" rel="noreferrer" className="btn btn-ghost btn-sm">
                  <ExternalLink size={13} /> Replay
                </a>
              )}
              {app.job?.job_url && (
                <a href={app.job.job_url} target="_blank" rel="noreferrer" className="btn btn-ghost btn-sm">
                  <ExternalLink size={13} /> Job
                </a>
              )}
              <span className={`badge badge-${app.status === 'submitted' ? 'applied' : app.status === 'failed' ? 'failed' : 'applying'}`}>
                {app.status}
              </span>
            </div>
          </div>
        </div>
      ))}
    </div>
  )
}
