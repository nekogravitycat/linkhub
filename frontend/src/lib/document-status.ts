// nginx renders 404 and 429 responses with this app's index.html (error_page)
// while keeping the original status code and URL. The HTTP status of the page
// load is how the app knows which screen to show.
//
// Returns undefined where the browser does not expose it (responseStatus is
// missing in older browsers); callers fall back to the not-found screen.
export function documentStatus(): number | undefined {
  const [nav] = performance.getEntriesByType("navigation") as PerformanceNavigationTiming[]
  return nav?.responseStatus || undefined
}
