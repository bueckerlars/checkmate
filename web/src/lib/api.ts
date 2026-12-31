import { session } from './session'

/** The code is translated by the global error handler in main.ts. */
export class ApiError extends Error {}

/** Gives up after 20 seconds, because a bad connection can stay silent for minutes. */
export async function api<T = null>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await fetch(`/api${path}`, {
    method,
    headers: { 'Content-Type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    signal: AbortSignal.timeout(20_000),
  }).catch(() => {
    throw new ApiError('offline')
  })
  if (!response.ok) {
    const data = await response.json().catch(() => null) // a proxy in front of the server may answer something else
    if (data?.error === 'login_required') session.user = null // App.vue then opens the login page
    throw new ApiError(data?.error ?? 'offline')
  }
  return response.json().catch(() => {
    throw new ApiError('offline') // cut off, or the login page of a public network
  })
}

export async function loadSession() {
  Object.assign(session, await api<typeof session>('GET', '/status'))
}

export async function logout() {
  await api('POST', '/logout')
  await loadSession() // without a user, App.vue opens the login page
}

export function saveFile(text: string, name: string) {
  const url = URL.createObjectURL(new Blob([text]))
  Object.assign(document.createElement('a'), { href: url, download: name }).click()
  setTimeout(() => URL.revokeObjectURL(url), 60_000) // some browsers start reading late
}
