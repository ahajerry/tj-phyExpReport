import { useEffect, useRef } from "react"

let nextVisit = Promise.resolve()

export function usePageviews(locationKey: string) {
  const previous = useRef<string | null>(null)
  useEffect(() => {
    if (previous.current === locationKey) return
    previous.current = locationKey
    const eventId = crypto.randomUUID()
    nextVisit = nextVisit
      .then(async () => {
        await fetch("/api/stats/pageviews", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ eventId }),
          keepalive: true,
        })
      })
      .catch(() => {})
  }, [locationKey])
}
