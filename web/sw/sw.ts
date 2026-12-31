/// <reference lib="webworker" />
// The service worker shows push notifications. Vite builds it into one file next to index.html.
import { localPath } from '@/lib/next'
import { de } from '@/locales/de'
import { en } from '@/locales/en'

declare const self: ServiceWorkerGlobalScope

/** Mirrors app.Message and what deliver adds to it. */
interface Message {
  kind: string
  name?: string
  result?: string
  path: string
  locale: string
}

// internal/adapter/ntfy/ntfy.go does the same for ntfy.
function words({ kind, name = '', result, locale }: Message): [title: string, body: string] {
  const t = locale === 'de' ? de : en
  switch (kind) {
    case 'challenge':
      return [t.pushChallenge, t.pushChallengeText(name)]
    case 'accepted':
      return [t.pushAccepted, t.pushAcceptedText(name)]
    case 'turn':
      return [t.pushTurn, t.pushTurnText(name)]
    case 'draw':
      return [t.pushDraw, t.pushDrawText(name)]
    case 'chat':
      return [t.pushChat, t.pushChatText(name)]
    case 'friend':
      return [t.pushFriend, t.pushFriendText(name)]
    case 'end': {
      const title = { won: t.youWon, lost: t.youLost, drawn: t.isDraw }[result ?? ''] ?? t.isAborted
      return [title, t.pushEndText(name)]
    }
  }
  return [t.pushTestTitle, t.pushTestText]
}

self.addEventListener('install', () => void self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  let title = 'checkmate' // browsers take the permission away if a push shows nothing
  let body = ''
  let path = '/'
  try {
    const message: Message = event.data!.json()
    ;[title, body] = words(message)
    path = message.path
  } catch (error) {
    console.error(error)
  }
  // The latest news about a game replaces the one before.
  event.waitUntil(self.registration.showNotification(title, { body, icon: '/icon-192.png', data: path, tag: path }))
})

async function open(path: string) {
  const [client] = await self.clients.matchAll({ type: 'window' }) // the one used last comes first
  if (!client) return self.clients.openWindow(path)
  await client.focus()
  const { pathname, search } = new URL(client.url)
  if (pathname + search !== path) await client.navigate(path) // otherwise keep what is typed there
}

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  event.waitUntil(open(localPath(event.notification.data)))
})
