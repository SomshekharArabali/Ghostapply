import { useState, useEffect } from 'react'
import { Plus, Trash2, RefreshCw, Globe } from 'lucide-react'
import { api } from '../lib/api.js'
import { portals } from '../lib/defaults.js'

export default function Sources({ onSourcesChange }) {
  const [sources, setSources]   = useState([])
  const [loading, setLoading]   = useState(true)
  const [adding, setAdding]     = useState(false)
  const [crawling, setCrawling] = useState({})
  const [form, setForm] = useState({
    id: '', name: '', url: '', goal: '',
    interval_min: 60, relevance_threshold: 60,
  })

  useEffect(() => {
    load()
  }, [])

  async function load() {
    try {
      const data = await api.listSources()
      setSources(data || [])
      if (onSourcesChange) onSourcesChange(data || [])
    } finally {
      setLoading(false)
    }
  }

  async function addDefault(portal) {
    try {
      await api.createSource(portal)
      await load()
    } catch (e) {
      alert(e.message)
    }
  }

  async function handleSubmit(e) {
    e.preventDefault()
    if (!form.id || !form.url) return
    try {
      await api.createSource(form)
      setForm({ id: '', name: '', url: '', goal: '', interval_min: 60, relevance_threshold: 60 })
      setAdding(false)
      await load()
    } catch (e) {
      alert(e.message)
    }
  }

  async function handleDelete(id) {
    if (!confirm('Remove this job board? Discovered jobs will remain.')) return
    await api.deleteSource(id)
    await load()
  }

  async function handleCrawl(id) {
    setCrawling(c => ({ ...c, [id]: true }))
    try {
      await api.triggerCrawl(id)
    } catch (e) {
      alert(e.message)
    } finally {
      setTimeout(() => setCrawling(c => ({ ...c, [id]: false })), 3000)
    }
  }

  const existingIds = new Set(sources.map(s => s.id))

  return (
    <div style={{ padding: '32px 36px', maxWidth: 960, margin: '0 auto' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', marginBottom: 4 }}>Job Boards</h1>
          <p style={{ color: 'var(--text2)', fontSize: '0.9rem' }}>Configure which sites GhostApply monitors.</p>
        </div>
        <button className="btn btn-primary" onClick={() => setAdding(a => !a)}>
          <Plus size={15} /> Add custom
        </button>
      </div>

      {/* Quick-add defaults */}
      <div style={{ marginBottom: 24 }}>
        <div className="label" style={{ marginBottom: 10 }}>Quick-add</div>
        <div style={{ display: 'flex', gap: 8, flexWrap: 'wrap' }}>
          {portals.map(p => (
            <button
              key={p.id}
              className="btn btn-ghost btn-sm"
              disabled={existingIds.has(p.id)}
              onClick={() => addDefault(p)}
            >
              {existingIds.has(p.id) ? '✓ ' : '+ '}{p.name}
            </button>
          ))}
        </div>
      </div>

      {/* Add custom form */}
      {adding && (
        <div className="card animate-in" style={{ marginBottom: 20 }}>
          <div style={{ fontFamily: 'var(--font-display)', fontWeight: 700, marginBottom: 14 }}>
            Add custom job board
          </div>
          <form onSubmit={handleSubmit}>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginBottom: 12 }}>
              <div>
                <div className="label">ID (slug)</div>
                <input placeholder="e.g. google_careers" value={form.id} onChange={e => setForm(f => ({ ...f, id: e.target.value }))} />
              </div>
              <div>
                <div className="label">Name</div>
                <input placeholder="Google Careers" value={form.name} onChange={e => setForm(f => ({ ...f, name: e.target.value }))} />
              </div>
            </div>
            <div style={{ marginBottom: 12 }}>
              <div className="label">URL</div>
              <input placeholder="https://careers.google.com/jobs" value={form.url} onChange={e => setForm(f => ({ ...f, url: e.target.value }))} />
            </div>
            <div style={{ marginBottom: 12 }}>
              <div className="label">TinyFish goal (optional — auto-generated if blank)</div>
              <textarea
                placeholder='Navigate to the jobs page. Search for "{role}" in "{location}". Extract listings as JSON array: [{title, company, location, job_url, salary, posted_at}].'
                value={form.goal}
                onChange={e => setForm(f => ({ ...f, goal: e.target.value }))}
                style={{ minHeight: 80 }}
              />
              <p style={{ fontSize: '0.75rem', color: 'var(--text3)', marginTop: 4 }}>
                Use {'{role}'} and {'{location}'} — they get replaced with your profile.
              </p>
            </div>
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginBottom: 16 }}>
              <div>
                <div className="label">Crawl interval (minutes)</div>
                <input type="number" min={15} value={form.interval_min} onChange={e => setForm(f => ({ ...f, interval_min: Number(e.target.value) }))} />
              </div>
              <div>
                <div className="label">Min relevance score (0 = keep all)</div>
                <input type="number" min={0} max={100} value={form.relevance_threshold} onChange={e => setForm(f => ({ ...f, relevance_threshold: Number(e.target.value) }))} />
              </div>
            </div>
            <div style={{ display: 'flex', gap: 8 }}>
              <button type="submit" className="btn btn-primary">Add & start crawling</button>
              <button type="button" className="btn btn-ghost" onClick={() => setAdding(false)}>Cancel</button>
            </div>
          </form>
        </div>
      )}

      {/* Source list */}
      {loading && <div className="empty-state"><div className="spinner" /></div>}

      {!loading && sources.length === 0 && (
        <div className="empty-state">
          <Globe size={36} />
          <p>No job boards added yet. Quick-add one above.</p>
        </div>
      )}

      {sources.map(src => (
        <div key={src.id} className="card animate-in" style={{ marginBottom: 10 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 12 }}>
            <div style={{ flex: 1, minWidth: 0 }}>
              <div style={{ fontWeight: 600 }}>{src.name || src.id}</div>
              <div style={{ fontSize: '0.8rem', color: 'var(--text3)', marginTop: 2 }}>
                <a href={src.url} target="_blank" rel="noreferrer" style={{ color: 'var(--text3)' }}>{src.url}</a>
              </div>
              <div style={{ fontSize: '0.75rem', color: 'var(--text3)', marginTop: 4 }}>
                Every {src.interval_min} min · relevance ≥ {src.relevance_threshold}
              </div>
            </div>
            <div style={{ display: 'flex', gap: 6 }}>
              <button
                className="btn btn-ghost btn-sm"
                onClick={() => handleCrawl(src.id)}
                disabled={crawling[src.id]}
              >
                {crawling[src.id]
                  ? <><span className="spinner" style={{ width: 12, height: 12 }} /> Crawling…</>
                  : <><RefreshCw size={13} /> Crawl now</>}
              </button>
              <button className="btn btn-danger btn-sm" onClick={() => handleDelete(src.id)}>
                <Trash2 size={13} />
              </button>
            </div>
          </div>
        </div>
      ))}
    </div>
  )
}
