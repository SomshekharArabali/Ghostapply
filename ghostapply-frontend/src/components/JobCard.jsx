import { useState } from 'react'
import { MapPin, Clock, DollarSign, ExternalLink, Zap, BarChart2, ChevronDown, ChevronUp } from 'lucide-react'
import { formatDistanceToNow } from 'date-fns'
import AnalysisPanel from './AnalysisPanel.jsx'
import { api } from '../lib/api.js'

function ScoreRing({ score }) {
  if (!score) return null
  const cls = score >= 75 ? 'score-high' : score >= 50 ? 'score-mid' : 'score-low'
  return <div className={`score-ring ${cls}`}>{score}</div>
}

function StatusBadge({ status }) {
  const map = {
    new: 'badge-new',
    updated: 'badge-updated',
    applied: 'badge-applied',
    applying: 'badge-applying',
    apply_failed: 'badge-failed',
    skipped: 'badge-skipped',
  }
  return <span className={`badge ${map[status] || 'badge-skipped'}`}>{status?.replace('_', ' ')}</span>
}

export default function JobCard({ job, onUpdate }) {
  const [expanded, setExpanded] = useState(false)
  const [applying, setApplying] = useState(false)
  const [analysisOpen, setAnalysisOpen] = useState(false)
  const [analysisPending, setAnalysisPending] = useState(false)
  const [analysis, setAnalysis] = useState(null)

  const postedAgo = job.last_updated
    ? formatDistanceToNow(new Date(job.last_updated), { addSuffix: true })
    : job.posted_at || '—'

  async function handleApply() {
    if (applying) return
    setApplying(true)
    try {
      await api.applyToJob(job.id)
      if (onUpdate) onUpdate({ ...job, status: 'applying' })
    } catch (e) {
      alert('Apply failed: ' + e.message)
    } finally {
      setApplying(false)
    }
  }

  async function handleAnalyze() {
    setAnalysisOpen(true)
    if (analysis) return
    setAnalysisPending(true)
    try {
      await api.triggerAnalysis(job.id)
      // Poll until ready
      const poll = setInterval(async () => {
        try {
          const a = await api.getAnalysis(job.id)
          setAnalysis(a)
          setAnalysisPending(false)
          clearInterval(poll)
        } catch {}
      }, 5000)
      // Auto-stop after 10 min
      setTimeout(() => clearInterval(poll), 600000)
    } catch (e) {
      setAnalysisPending(false)
    }
  }

  const canApply = !['applied', 'applying'].includes(job.status)

  return (
    <div className="card animate-in" style={{ marginBottom: 12 }}>
      {/* Top row */}
      <div style={{ display: 'flex', alignItems: 'flex-start', gap: 14 }}>
        <ScoreRing score={job.relevance_score} />

        <div style={{ flex: 1, minWidth: 0 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, flexWrap: 'wrap' }}>
            <span style={{
              fontFamily: 'var(--font-display)',
              fontWeight: 700,
              fontSize: '0.975rem',
              letterSpacing: '-0.01em',
            }}>
              {job.title}
            </span>
            <StatusBadge status={job.status} />
            {job.version > 1 && (
              <span className="badge" style={{ background: 'var(--bg4)', color: 'var(--text3)' }}>v{job.version}</span>
            )}
          </div>

          <div style={{ color: 'var(--text2)', fontSize: '0.875rem', marginTop: 3 }}>
            {job.company}
          </div>

          <div style={{
            display: 'flex', gap: 14, marginTop: 8, flexWrap: 'wrap',
            fontSize: '0.8rem', color: 'var(--text3)',
          }}>
            {job.location && (
              <span style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <MapPin size={12} /> {job.location}
              </span>
            )}
            {job.salary && job.salary !== 'Not disclosed' && (
              <span style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                <DollarSign size={12} /> {job.salary}
              </span>
            )}
            <span style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
              <Clock size={12} /> {postedAgo}
            </span>
            <span style={{
              display: 'flex', alignItems: 'center', gap: 4,
              color: 'var(--text3)', textTransform: 'uppercase',
              fontSize: '0.72rem', letterSpacing: '0.05em',
            }}>
              via {job.source_id}
            </span>
          </div>
        </div>

        {/* Actions */}
        <div style={{ display: 'flex', gap: 6, flexShrink: 0, flexWrap: 'wrap', justifyContent: 'flex-end' }}>
          <a
            href={job.job_url}
            target="_blank"
            rel="noreferrer"
            className="btn btn-ghost btn-sm"
          >
            <ExternalLink size={13} /> View
          </a>
          <button className="btn btn-ghost btn-sm" onClick={handleAnalyze}>
            <BarChart2 size={13} /> Analyze
          </button>
          <button
            className="btn btn-primary btn-sm"
            onClick={handleApply}
            disabled={!canApply || applying}
          >
            {applying ? <><span className="spinner" style={{ width: 12, height: 12 }} /> Sending…</> : <><Zap size={13} /> Apply</>}
          </button>
          <button
            className="btn btn-ghost btn-sm"
            onClick={() => setExpanded(e => !e)}
            style={{ padding: '6px 8px' }}
          >
            {expanded ? <ChevronUp size={14} /> : <ChevronDown size={14} />}
          </button>
        </div>
      </div>

      {/* Expanded description */}
      {expanded && job.description && (
        <div style={{
          marginTop: 14, paddingTop: 14,
          borderTop: '1px solid var(--border)',
          fontSize: '0.85rem', color: 'var(--text2)',
          lineHeight: 1.7,
        }}>
          {job.description}
        </div>
      )}

      {/* Analysis panel */}
      {analysisOpen && (
        <AnalysisPanel
          analysis={analysis}
          pending={analysisPending}
          job={job}
          onApply={handleApply}
          onClose={() => setAnalysisOpen(false)}
        />
      )}
    </div>
  )
}
