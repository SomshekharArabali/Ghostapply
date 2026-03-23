import { useState, useEffect, useCallback } from 'react'
import { api } from '../lib/api'

export function useJobs() {
  const [jobs, setJobs] = useState([])
  const [loading, setLoading] = useState(true)

  const load = useCallback(async () => {
    try {
      const data = await api.listJobs()
      setJobs(data || [])
    } catch (e) {
      console.error('useJobs:', e)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  // Called from SSE handler in parent
  const prependJob = useCallback((job) => {
    setJobs(prev => {
      const exists = prev.find(j => j.id === job.id)
      if (exists) {
        return prev.map(j => j.id === job.id ? job : j)
      }
      return [job, ...prev]
    })
  }, [])

  const updateJob = useCallback((job) => {
    setJobs(prev => prev.map(j => j.id === job.id ? job : j))
  }, [])

  return { jobs, loading, reload: load, prependJob, updateJob }
}
