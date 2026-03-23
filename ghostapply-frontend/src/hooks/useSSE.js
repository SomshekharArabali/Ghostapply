import { useEffect, useRef } from 'react'
import { subscribeToEvents } from '../lib/api'

// useSSE subscribes to the backend SSE stream.
// onMessage is called with each parsed message object.
export function useSSE(onMessage) {
  const handlerRef = useRef(onMessage)
  handlerRef.current = onMessage

  useEffect(() => {
    const unsub = subscribeToEvents((msg) => handlerRef.current(msg))
    return unsub
  }, [])
}
