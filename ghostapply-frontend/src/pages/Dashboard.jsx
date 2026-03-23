import { Briefcase, Send, Globe, TrendingUp } from 'lucide-react'

function StatCard({ icon: Icon, label, value, color }) {
  return (
    <div className="card" style={{ display: 'flex', alignItems: 'center', gap: 14 }}>
      <div style={{
        width: 44, height: 44, borderRadius: 10, flexShrink: 0,
        background: color + '20',
        display: 'flex', alignItems: 'center', justifyContent: 'center',
      }}>
        <Icon size={20} color={color} />
      </div>
      <div>
        <div style={{ fontSize: '1.6rem', fontFamily: 'var(--font-display)', fontWeight: 800, lineHeight: 1 }}>
          {value}
        </div>
        <div style={{ fontSize: '0.8rem', color: 'var(--text3)', marginTop: 3 }}>{label}</div>
      </div>
    </div>
  )
}

export default function Dashboard({ jobs, applications, sources }) {
  const newJobs     = jobs.filter(j => j.status === 'new').length
  const appliedJobs = jobs.filter(j => j.status === 'applied').length
  const totalJobs   = jobs.length
  const highMatch   = jobs.filter(j => j.relevance_score >= 75).length

  const recentJobs = [...jobs]
    .sort((a, b) => new Date(b.last_updated) - new Date(a.last_updated))
    .slice(0, 5)

  return (
    <div style={{ padding: '32px 36px', maxWidth: 960, margin: '0 auto' }}>
      <div style={{ marginBottom: 28 }}>
        <h1 style={{ fontSize: '1.75rem', marginBottom: 4 }}>Dashboard</h1>
        <p style={{ color: 'var(--text2)', fontSize: '0.9rem' }}>
          GhostApply is watching {sources.length} job board{sources.length !== 1 ? 's' : ''} for you.
        </p>
      </div>

      {/* Stats grid */}
      <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fit, minmax(180px, 1fr))', gap: 12, marginBottom: 28 }}>
        <StatCard icon={Briefcase}   label="Total jobs found"  value={totalJobs}   color="var(--accent)" />
        <StatCard icon={TrendingUp}  label="New this session"  value={newJobs}     color="var(--green)" />
        <StatCard icon={Send}        label="Applied"           value={appliedJobs} color="var(--blue)" />
        <StatCard icon={Globe}       label="Job boards active" value={sources.length} color="var(--amber)" />
      </div>

      {/* High match jobs */}
      {highMatch > 0 && (
        <div className="card" style={{ marginBottom: 20, borderColor: 'rgba(124,106,247,0.3)', background: 'rgba(124,106,247,0.05)' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 4 }}>
            <div className="animate-pulse" style={{ width: 8, height: 8, borderRadius: '50%', background: 'var(--accent)' }} />
            <span style={{ fontWeight: 600, fontSize: '0.9rem' }}>{highMatch} high-match jobs found</span>
          </div>
          <p style={{ fontSize: '0.82rem', color: 'var(--text2)' }}>
            These jobs scored 75+ relevance against your profile. Head to Jobs tab to apply.
          </p>
        </div>
      )}

      {/* Recent activity */}
      <div>
        <div className="label" style={{ marginBottom: 12 }}>Recent activity</div>
        {recentJobs.length === 0 ? (
          <div className="empty-state">
            <Briefcase size={36} />
            <p>No jobs yet. Add a job board in the Job Boards tab to start crawling.</p>
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 8 }}>
            {recentJobs.map(job => (
              <div key={job.id} className="card" style={{ padding: '12px 16px', display: 'flex', alignItems: 'center', gap: 12 }}>
                <div style={{ flex: 1, minWidth: 0 }}>
                  <div style={{ fontWeight: 500, fontSize: '0.875rem', overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}>
                    {job.title}
                  </div>
                  <div style={{ fontSize: '0.78rem', color: 'var(--text3)' }}>{job.company} · {job.source_id}</div>
                </div>
                {job.relevance_score > 0 && (
                  <div style={{
                    fontSize: '0.8rem', fontWeight: 600,
                    color: job.relevance_score >= 75 ? 'var(--green)' : job.relevance_score >= 50 ? 'var(--amber)' : 'var(--red)',
                  }}>
                    {job.relevance_score}%
                  </div>
                )}
                <span className={`badge badge-${job.status === 'applied' ? 'applied' : job.status === 'new' ? 'new' : 'updated'}`}>
                  {job.status}
                </span>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  )
}
