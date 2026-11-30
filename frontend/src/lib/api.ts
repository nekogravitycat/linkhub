export type UnlockResult =
  | { kind: "ok"; url: string }
  | { kind: "wrong-password" }
  | { kind: "not-found" }
  | { kind: "rate-limited" }
  | { kind: "error" }

// The target is navigated to with location.replace(), which would run a
// javascript: URL in this page's origin. Only ever follow http(s) targets.
function isHttpUrl(value: unknown): value is string {
  if (typeof value !== "string") return false
  try {
    const { protocol } = new URL(value)
    return protocol === "http:" || protocol === "https:"
  } catch {
    return false
  }
}

export async function unlock(slug: string, password: string): Promise<UnlockResult> {
  let res: Response
  try {
    res = await fetch(`/_/api/unlock/${encodeURIComponent(slug)}`, {
      method: "POST",
      // application/json is required by the backend: browsers cannot send it
      // cross-site without a CORS preflight.
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ password }),
      cache: "no-store",
    })
  } catch {
    return { kind: "error" }
  }

  switch (res.status) {
    case 200: {
      const data = await res.json().catch(() => null)
      return isHttpUrl(data?.url) ? { kind: "ok", url: data.url } : { kind: "error" }
    }
    case 401:
      return { kind: "wrong-password" }
    case 404:
      return { kind: "not-found" }
    case 429:
      return { kind: "rate-limited" }
    default:
      return { kind: "error" }
  }
}
