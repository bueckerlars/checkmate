import { useLocalStorage } from '@vueuse/core'
import { watchEffect } from 'vue'
import { de } from '@/locales/de'
import type { Messages } from '@/locales/en'
import { en } from '@/locales/en'

type Args<K extends keyof Messages> = Messages[K] extends (...args: infer A) => string ? A : []

export const locale = useLocalStorage<'en' | 'de'>('locale', navigator.language.startsWith('de') ? 'de' : 'en')
watchEffect(() => {
  document.documentElement.lang = locale.value
})

export function t<K extends keyof Messages>(key: K, ...args: Args<K>): string {
  const message = (locale.value === 'de' ? de : en)[key] as string | ((...args: unknown[]) => string)
  return typeof message === 'function' ? message(...args) : message
}

export function errorText(code: string) {
  return t((code in en ? code : 'server_error') as 'server_error')
}

/** Without minutes, because the server only knows the last use of a device to the hour. */
export const hourText = (seconds: number) =>
  new Date(seconds * 1000).toLocaleString(locale.value, {
    day: 'numeric',
    month: 'short',
    year: 'numeric',
    hour: 'numeric',
  })

export const dateText = (seconds: number) =>
  new Date(seconds * 1000).toLocaleDateString(locale.value, { day: 'numeric', month: 'short', year: 'numeric' })

export const timeText = (seconds: number) =>
  new Date(seconds * 1000).toLocaleString(locale.value, { dateStyle: 'short', timeStyle: 'short' })
