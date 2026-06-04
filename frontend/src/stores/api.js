// services/api.js
import { useAuthStore } from "@/stores/auth"
import { config } from "@/config"
import { throwIfNotOk } from "@/services/errorParser"

let refreshPromise = null

/** Do not attach session refresh logic to login (avoids refresh loops on bad password while an old token exists). */
const PATHS_SKIP_TOKEN_REFRESH = new Set(["/v1/tokens/authentication"])

/**
 * @param {string|null|undefined} expiry ISO date string from API
 * @param {number} skewMs refresh this many ms before actual expiry
 */
function isAccessTokenExpired(expiry, skewMs = 30_000) {
  if (expiry == null || expiry === "") return false
  const t = new Date(expiry).getTime()
  if (!Number.isFinite(t)) return false
  return Date.now() >= t - skewMs
}

function buildHeaders(auth, options) {
  const headers = new Headers(options.headers || {})
  if (auth.token) headers.set("Authorization", `Bearer ${auth.token}`)
  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json")
  }
  return headers
}

function refreshEmail(auth) {
  return auth.authEmail || auth.user?.email || null
}

async function performRefresh() {
  const auth = useAuthStore()
  const email = refreshEmail(auth)
  if (!email || !auth.refreshToken) {
    auth.logout()
    throw new Error("Cannot refresh session: missing email or refresh token")
  }

  try {
    const refreshRes = await fetch(`${config.apiUrl}/v1/tokens/refresh`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        email,
        refresh_token: auth.refreshToken,
      }),
    })
    await throwIfNotOk(refreshRes)
    const data = await refreshRes.json()
    const at = data?.access_token
    const token = at?.token ?? null
    const expiry = at?.expiry ?? at?.expity ?? null
    auth.setAccessToken(token, expiry)
  } catch (e) {
    auth.logout()
    throw e
  }
}

/** Single-flight refresh for concurrent callers. */
function refreshAccessToken() {
  if (!refreshPromise) {
    refreshPromise = performRefresh().finally(() => {
      refreshPromise = null
    })
  }
  return refreshPromise
}

async function ensureValidAccessToken(path) {
  if (PATHS_SKIP_TOKEN_REFRESH.has(path)) return
  const auth = useAuthStore()
  if (!auth.refreshToken || !auth.token) return
  if (!isAccessTokenExpired(auth.expiry)) return
  await refreshAccessToken()
}

export async function apiRequest(path, options = {}) {
  const url = `${config.apiUrl}${path}`
  const auth = useAuthStore()

  await ensureValidAccessToken(path)

  let headers = buildHeaders(auth, options)
  let res = await fetch(url, { ...options, headers })

  if (res.status === 401 && !PATHS_SKIP_TOKEN_REFRESH.has(path) && auth.refreshToken) {
    try {
      await refreshAccessToken()
      headers = buildHeaders(auth, options)
      res = await fetch(url, { ...options, headers })
    } catch {
      // performRefresh already logged out on hard failure; surface original 401
    }
  }

  await throwIfNotOk(res)
  return res.status === 204 ? null : res.json()
}

export const api = {
  get: (path) => apiRequest(path),
  post: (path, body) => apiRequest(path, { method: "POST", body: JSON.stringify(body) }),
  patch: (path, body) => apiRequest(path, { method: "PATCH", body: JSON.stringify(body) }),
  put: (path, body) => apiRequest(path, { method: "PUT", body: JSON.stringify(body) }),
  delete: (path) => apiRequest(path, { method: "DELETE" }),
}
