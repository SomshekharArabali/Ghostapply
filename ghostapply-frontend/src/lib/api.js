const BASE = '/api'

async function request(method, path, body) {
  const opts = {
    method,
    headers: { 'Content-Type': 'application/json' },
  }
  if (body) opts.body = JSON.stringify(body)
  const res = await fetch(BASE + path, opts)
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`)
  return data
}

export const api = {
  // Profile
  getProfile:    ()  => request('GET',  '/profile'),
  saveProfile:   (p) => request('POST', '/profile', p),

  // Sources
  listSources:   ()       => request('GET',    '/sources'),
  createSource:  (s)      => request('POST',   '/sources', s),
  deleteSource:  (id)     => request('DELETE', `/sources/${id}`),
  triggerCrawl:  (id)     => request('POST',   `/sources/${id}/crawl`),

  // Jobs
  listJobs:         ()           => request('GET',  '/jobs'),
  listJobsBySource: (sid)        => request('GET',  `/jobs/${sid}`),
  triggerAnalysis:  (jobId)      => request('POST', `/jobs/${encodeJobId(jobId)}/analyze`),
  getAnalysis:      (jobId)      => request('GET',  `/jobs/${encodeJobId(jobId)}/analysis`),
  applyToJob:       (jobId, cl)  => request('POST', `/jobs/${encodeJobId(jobId)}/apply`, { cover_letter: cl }),
  getApplication:   (jobId)      => request('GET',  `/jobs/${encodeJobId(jobId)}/application`),

  // Applications
  listApplications: () => request('GET', '/applications'),
}

function encodeJobId(id) {
  return encodeURIComponent(id)
}

// SSE subscription
export function subscribeToEvents(onMessage) {
  const es = new EventSource('/api/events')
  es.onmessage = (e) => {
    try {
      const msg = JSON.parse(e.data)
      onMessage(msg)
    } catch {}
  }
  es.onerror = () => { /* auto-reconnects */ }
  return () => es.close()
}
