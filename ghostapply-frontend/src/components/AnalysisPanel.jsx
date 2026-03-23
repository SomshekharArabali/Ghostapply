import { useState } from 'react'
import { X, CheckCircle, XCircle, Copy, Check, Zap } from 'lucide-react'

function Checklist({ items, tick = true }) {
  if (!items?.length) return null
  return (
    <ul style={{ listStyle: 'none', display: 'flex', flexDirection: 'column', gap: 5 }}>
      {items.map((item, i) => (
        <li key={i} style={{ display: 'flex', gap: 8, fontSize: '0.85rem', color: 'var(--text2)' }}>
          <span style={{ color: tick ? 'var(--green)' : 'var(--red)', flexShrink: 0, marginTop: 2 }}>
            {tick ? '✓' : '✗'}
          </span>
          {item}
        </li>
      ))}
    </ul>
  )
}

function Section({ title, children }) {
  return (
    <div style={{ marginBottom: 18 }}>
      <div className="label">{title}</div>
      {children}
    </div>
  )
}

export default function AnalysisPanel({ analysis, pending, job, onApply, onClose }) {
  const [copied, setCopied] = useState(false)

  function copyLetter() {
    navigator.clipboard.writeText(analysis.draft_cover_letter)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <div style={{
      marginTop: 16,
      paddingTop: 16,
      borderTop: '1px solid var(--border)',
      animation: 'slideIn 0.2s ease',
    }}>
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: 16 }}>
        <span style={{ fontFamily: 'var(--font-display)', fontWeight: 700, fontSize: '0.9rem' }}>
          AI Analysis
        </span>
        <button className="btn btn-ghost btn-sm" onClick={onClose} style={{ padding: '4px 8px' }}>
          <X size={14} />
        </button>
      </div>

      {pending && (
        <div style={{
          display: 'flex', alignItems: 'center', gap: 10,
          padding: '20px', background: 'var(--bg3)', borderRadius: 10,
          color: 'var(--text2)', fontSize: '0.875rem',
        }}>
          <div className="spinner" />
          GhostApply is reading the job page and building your analysis… (2–5 min)
        </div>
      )}

      {analysis && (
        <div>
          {/* Should apply + score */}
          <div style={{
            display: 'flex', gap: 12, alignItems: 'center',
            padding: '14px 16px',
            background: analysis.should_apply ? 'var(--green-bg)' : 'var(--red-bg)',
            borderRadius: 10,
            marginBottom: 16,
            border: `1px solid ${analysis.should_apply ? 'rgba(34,197,94,0.2)' : 'rgba(239,68,68,0.2)'}`,
          }}>
            {analysis.should_apply
              ? <CheckCircle size={20} color="var(--green)" />
              : <XCircle size={20} color="var(--red)" />}
            <div>
              <div style={{ fontWeight: 600, fontSize: '0.9rem', color: analysis.should_apply ? 'var(--green)' : 'var(--red)' }}>
                {analysis.should_apply ? 'Strong match — apply now' : 'Weak match — consider skipping'}
              </div>
              <div style={{ fontSize: '0.8rem', color: 'var(--text2)', marginTop: 2 }}>
                Match score: {analysis.match_score}/100
              </div>
            </div>
          </div>

          <Section title="Summary">
            <p style={{ fontSize: '0.875rem', color: 'var(--text2)', lineHeight: 1.7 }}>
              {analysis.summary}
            </p>
          </Section>

          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 16, marginBottom: 18 }}>
            <div>
              <div className="label">Why you match</div>
              <Checklist items={analysis.match_reasons} tick={true} />
            </div>
            <div>
              <div className="label">Gaps to address</div>
              <Checklist items={analysis.gap_reasons} tick={false} />
            </div>
          </div>

          {analysis.missing_skills?.length > 0 && (
            <Section title="Skills to mention / learn">
              <div style={{ display: 'flex', gap: 6, flexWrap: 'wrap' }}>
                {analysis.required_skills?.map(s => (
                  <span key={s} style={{
                    padding: '3px 10px', background: 'var(--bg4)',
                    borderRadius: 20, fontSize: '0.78rem', color: 'var(--text2)',
                  }}>{s}</span>
                ))}
                {analysis.missing_skills?.map(s => (
                  <span key={s} style={{
                    padding: '3px 10px', background: 'var(--red-bg)',
                    borderRadius: 20, fontSize: '0.78rem', color: 'var(--red)',
                    border: '1px solid rgba(239,68,68,0.2)',
                  }}>{s} ⚠</span>
                ))}
              </div>
            </Section>
          )}

          {analysis.salary_benchmark && (
            <Section title="Salary benchmark">
              <p style={{ fontSize: '0.85rem', color: 'var(--text2)' }}>{analysis.salary_benchmark}</p>
            </Section>
          )}

          {analysis.interview_tips?.length > 0 && (
            <Section title="Interview tips">
              <Checklist items={analysis.interview_tips} tick={true} />
            </Section>
          )}

          {/* Draft cover letter */}
          {analysis.draft_cover_letter && (
            <Section title="Draft cover letter">
              <div style={{
                background: 'var(--bg3)',
                border: '1px solid var(--border)',
                borderRadius: 10,
                padding: 14,
                position: 'relative',
              }}>
                <pre style={{
                  fontFamily: 'var(--font-body)',
                  fontSize: '0.82rem',
                  color: 'var(--text2)',
                  whiteSpace: 'pre-wrap',
                  lineHeight: 1.7,
                  margin: 0,
                }}>
                  {analysis.draft_cover_letter}
                </pre>
                <button
                  className="btn btn-ghost btn-sm"
                  onClick={copyLetter}
                  style={{ position: 'absolute', top: 10, right: 10 }}
                >
                  {copied ? <><Check size={13} /> Copied</> : <><Copy size={13} /> Copy</>}
                </button>
              </div>
              <p style={{ fontSize: '0.75rem', color: 'var(--text3)', marginTop: 8 }}>
                ⚠ Review before sending — GhostApply never auto-submits without your action.
              </p>
            </Section>
          )}

          {/* Apply from analysis panel */}
          {analysis.should_apply && onApply && (
            <button className="btn btn-primary" onClick={onApply} style={{ width: '100%', justifyContent: 'center' }}>
              <Zap size={15} fill="currentColor" /> Apply with this cover letter
            </button>
          )}
        </div>
      )}
    </div>
  )
}
