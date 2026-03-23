import { useState, useMemo } from 'react'
import { Search, SlidersHorizontal } from 'lucide-react'
import JobCard from '../components/JobCard.jsx'

const STATUSES = ['all', 'new', 'updated', 'applied', 'apply_failed']
const SOURCES  = ['all']

export default function Jobs({ jobs, onJobUpdate }) {
  const [search, setSearch]   = useState('')
  const [status, setStatus]   = useState('all')
  const [source, setSource]   = useState('all')
  const [minScore, setMinScore] = useState(0)
  const [showFilters, setShowFilters] = useState(false)

  const uniqueSources = useMemo(() => {
    const s = new Set(jobs.map(j => j.source_id).filter(Boolean))
    return ['all', ...s]
  }, [jobs])

  const filtered = useMemo(() => {
    return jobs
      .filter(j => {
        if (status !== 'all' && j.status !== status) return false
        if (source !== 'all' && j.source_id !== source) return false
        if (j.relevance_score > 0 && j.relevance_score < minScore) return false
        if (search) {
          const q = search.toLowerCase()
          return (
            j.title?.toLowerCase().includes(q) ||
            j.company?.toLowerCase().includes(q) ||
            j.location?.toLowerCase().includes(q)
          )
        }
        return true
      })
      .sort((a, b) => new Date(b.last_updated) - new Date(a.last_updated))
  }, [jobs, status, source, minScore, search])

  return (
    <div style={{ padding: '32px 36px', maxWidth: 960, margin: '0 auto' }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 24 }}>
        <div>
          <h1 style={{ fontSize: '1.75rem', marginBottom: 4 }}>Jobs</h1>
          <p style={{ color: 'var(--text2)', fontSize: '0.9rem' }}>
            {filtered.length} of {jobs.length} jobs
          </p>
        </div>
        <button className="btn btn-ghost" onClick={() => setShowFilters(f => !f)}>
          <SlidersHorizontal size={15} /> Filters
        </button>
      </div>

      {/* Search */}
      <div style={{ position: 'relative', marginBottom: 14 }}>
        <Search size={15} style={{ position: 'absolute', left: 12, top: '50%', transform: 'translateY(-50%)', color: 'var(--text3)' }} />
        <input
          placeholder="Search jobs, companies, locations…"
          value={search}
          onChange={e => setSearch(e.target.value)}
          style={{ paddingLeft: 36 }}
        />
      </div>

      {/* Filters */}
      {showFilters && (
        <div className="card animate-in" style={{ marginBottom: 16, display: 'flex', gap: 16, flexWrap: 'wrap', alignItems: 'flex-end' }}>
          <div style={{ flex: 1, minWidth: 140 }}>
            <div className="label">Status</div>
            <select value={status} onChange={e => setStatus(e.target.value)}>
              {STATUSES.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
          <div style={{ flex: 1, minWidth: 140 }}>
            <div className="label">Source</div>
            <select value={source} onChange={e => setSource(e.target.value)}>
              {uniqueSources.map(s => <option key={s} value={s}>{s}</option>)}
            </select>
          </div>
          <div style={{ flex: 1, minWidth: 160 }}>
            <div className="label">Min relevance score: {minScore}</div>
            <input type="range" min={0} max={100} step={5} value={minScore}
              onChange={e => setMinScore(Number(e.target.value))}
              style={{ padding: 0, border: 'none', background: 'transparent', cursor: 'pointer' }} />
          </div>
        </div>
      )}

      {/* Status quick-tabs */}
      <div style={{ display: 'flex', gap: 6, marginBottom: 18, flexWrap: 'wrap' }}>
        {STATUSES.map(s => (
          <button
            key={s}
            onClick={() => setStatus(s)}
            style={{
              padding: '5px 14px',
              borderRadius: 20,
              fontSize: '0.8rem',
              fontWeight: status === s ? 600 : 400,
              background: status === s ? 'var(--accent)' : 'var(--bg3)',
              color: status === s ? '#fff' : 'var(--text2)',
              border: '1px solid',
              borderColor: status === s ? 'var(--accent)' : 'var(--border)',
              cursor: 'pointer',
              transition: 'all 0.15s',
            }}
          >
            {s}
          </button>
        ))}
      </div>

      {/* Job list */}
      {filtered.length === 0 ? (
        <div className="empty-state">
          <Search size={36} />
          <p>No jobs match your filters.</p>
        </div>
      ) : (
        filtered.map(job => (
          <JobCard key={job.id} job={job} onUpdate={onJobUpdate} />
        ))
      )}
    </div>
  )
}
