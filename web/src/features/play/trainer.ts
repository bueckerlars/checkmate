import { useLocalStorage } from '@vueuse/core'

/** What the trainer shows, in this browser. */
export const shown = useLocalStorage(
  'trainer-shows',
  { ratings: true, better: true, bar: true, threats: true },
  { mergeDefaults: true },
)
export const options = ['ratings', 'better', 'bar', 'threats'] as const
