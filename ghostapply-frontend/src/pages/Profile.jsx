import { useState, useEffect } from 'react'
import { Save, User } from 'lucide-react'
import { api } from '../lib/api.js'

export default function Profile({ onProfileSaved }) {
  const [form, setForm] = useState({
    name: '', email: '', target_role: '', target_location: '',
    experience_yrs: 2, skills: '', salary_min: '', bio: '', resume_text: '',
  })
  const [saving, setSaving] = useState(false)
  const [saved, setSaved]   = useState(false)
  const [resumeFile, setResumeFile] = useState(null)

  useEffect(() => {
    api.getProfile().then(p => setForm(f => ({ ...f, ...p }))).catch(() => {})
  }, [])

  function field(key) {
    return { value: form[key] || '', onChange: e => setForm(f => ({ ...f, [key]: e.target.value })) }
  }

  async function handleResumeUpload(e) {
    const file = e.target.files[0]
    if (!file) return
    setResumeFile(file.name)
    // Read as text (works for .txt resumes; for PDF you'd parse server-side)
    const text = await file.text()
    setForm(f => ({ ...f, resume_text: text, resume_filename: file.name }))
  }

  async function handleSubmit(e) {
    e.preventDefault()
    setSaving(true)
    try {
      await api.saveProfile({ ...form, id: 'user', experience_yrs: Number(form.experience_yrs) })
      setSaved(true)
      if (onProfileSaved) onProfileSaved(form)
      setTimeout(() => setSaved(false), 2500)
    } catch (err) {
      alert('Save failed: ' + err.message)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div style={{ padding: '32px 36px', maxWidth: 720, margin: '0 auto' }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: '1.75rem', marginBottom: 4 }}>My Profile</h1>
        <p style={{ color: 'var(--text2)', fontSize: '0.9rem' }}>
          GhostApply uses this to find relevant jobs and write your cover letters.
        </p>
      </div>

      <form onSubmit={handleSubmit}>
        {/* Identity */}
        <div className="card" style={{ marginBottom: 16 }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 8, marginBottom: 16 }}>
            <User size={16} color="var(--accent)" />
            <span style={{ fontFamily: 'var(--font-display)', fontWeight: 700 }}>Identity</span>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
            <div>
              <div className="label">Full name</div>
              <input placeholder="Priya Sharma" {...field('name')} />
            </div>
            <div>
              <div className="label">Email</div>
              <input type="email" placeholder="priya@example.com" {...field('email')} />
            </div>
          </div>
        </div>

        {/* Job preferences */}
        <div className="card" style={{ marginBottom: 16 }}>
          <div style={{ fontFamily: 'var(--font-display)', fontWeight: 700, marginBottom: 16 }}>
            Job preferences
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12, marginBottom: 12 }}>
            <div>
              <div className="label">Target role</div>
              <input placeholder="Senior Backend Engineer" {...field('target_role')} />
            </div>
            <div>
              <div className="label">Target location</div>
              <input placeholder="Remote, Pune, Bangalore" {...field('target_location')} />
            </div>
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 12 }}>
            <div>
              <div className="label">Years of experience</div>
              <input type="number" min={0} max={40} {...field('experience_yrs')} />
            </div>
            <div>
              <div className="label">Minimum salary</div>
              <input placeholder="₹20 LPA / $80k" {...field('salary_min')} />
            </div>
          </div>
        </div>

        {/* Skills + bio */}
        <div className="card" style={{ marginBottom: 16 }}>
          <div style={{ fontFamily: 'var(--font-display)', fontWeight: 700, marginBottom: 16 }}>
            Skills & background
          </div>
          <div style={{ marginBottom: 12 }}>
            <div className="label">Key skills (comma separated)</div>
            <input placeholder="Go, Python, PostgreSQL, AWS, Docker, Kubernetes" {...field('skills')} />
          </div>
          <div>
            <div className="label">Bio / cover letter seed</div>
            <textarea
              placeholder="2-3 sentences about yourself. Used to generate cover letters. E.g. I'm a backend engineer with 4 years building distributed systems at fintech startups. I care about reliability, clean APIs, and shipping fast."
              style={{ minHeight: 80 }}
              {...field('bio')}
            />
          </div>
        </div>

        {/* Resume */}
        <div className="card" style={{ marginBottom: 20 }}>
          <div style={{ fontFamily: 'var(--font-display)', fontWeight: 700, marginBottom: 12 }}>
            Resume
          </div>
          <div style={{ marginBottom: 12 }}>
            <div className="label">Upload resume (.txt or paste below)</div>
            <input
              type="file"
              accept=".txt,.md"
              onChange={handleResumeUpload}
              style={{ padding: '8px', background: 'var(--bg3)', border: '1px solid var(--border)', borderRadius: 8, cursor: 'pointer' }}
            />
            {resumeFile && <div style={{ fontSize: '0.78rem', color: 'var(--green)', marginTop: 6 }}>✓ Loaded: {resumeFile}</div>}
          </div>
          <div>
            <div className="label">Or paste resume text</div>
            <textarea
              placeholder="Paste your resume text here — used by AI to match jobs and write cover letters."
              style={{ minHeight: 140 }}
              {...field('resume_text')}
            />
          </div>
        </div>

        <button
          type="submit"
          className="btn btn-primary"
          disabled={saving}
          style={{ width: '100%', justifyContent: 'center', padding: '12px' }}
        >
          {saving
            ? <><span className="spinner" style={{ width: 14, height: 14 }} /> Saving…</>
            : saved
            ? '✓ Saved!'
            : <><Save size={15} /> Save profile</>}
        </button>
      </form>
    </div>
  )
}
