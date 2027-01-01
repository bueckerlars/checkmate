import { watch } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import AuthPage from './features/account/AuthPage.vue'
import SettingsPage from './features/account/SettingsPage.vue'
import WelcomePage from './features/account/WelcomePage.vue'
import FriendsPage from './features/play/FriendsPage.vue'
import GamePage from './features/play/GamePage.vue'
import ImportPage from './features/play/ImportPage.vue'
import NewGamePage from './features/play/NewGamePage.vue'
import PlayPage from './features/play/PlayPage.vue'
import ProfilePage from './features/play/ProfilePage.vue'
import { locale, t } from './lib/i18n'
import { localPath } from './lib/next'
import { session } from './lib/session'
import { onboardingSteps } from './lib/types'

declare module 'vue-router' {
  interface RouteMeta {
    title?:
      | 'play'
      | 'newGame'
      | 'importPgn'
      | 'friends'
      | 'games'
      | 'settings'
      | 'loginTitle'
      | 'register'
      | 'resetTitle'
      | 'welcome'
    /** Without the navigation of the app. */
    bare?: boolean
  }
}

export const router = createRouter({
  history: createWebHistory(),
  scrollBehavior: (_to, _from, saved) => saved ?? { top: 0 },
  routes: [
    { path: '/', component: PlayPage, meta: { title: 'play' } },
    { path: '/games', component: ProfilePage, meta: { title: 'games' } },
    { path: '/games/new/:opponent(friend|engine|trainer|\\d+)?', component: NewGamePage, meta: { title: 'newGame' } },
    { path: '/games/import', component: ImportPage, meta: { title: 'importPgn' } },
    { path: '/games/:id(\\d+)', component: GamePage },
    { path: '/friends', component: FriendsPage, meta: { title: 'friends' } },
    { path: '/users/:id(\\d+)', component: ProfilePage },
    { path: '/settings/:section?', component: SettingsPage, meta: { title: 'settings' } },
    { path: '/welcome/:step?', component: WelcomePage, meta: { title: 'welcome', bare: true } },
    { path: '/login', component: AuthPage, meta: { title: 'loginTitle', public: true } },
    { path: '/register', component: AuthPage, meta: { title: 'register', public: true } },
    { path: '/reset', component: AuthPage, meta: { title: 'resetTitle', public: true } },
    { path: '/:rest(.*)', redirect: '/' },
  ],
})

router.beforeEach((to) => {
  const { user } = session
  const query = to.meta.public || to.path === '/' ? {} : { next: to.fullPath }
  if (session.registration === 'setup' && to.path !== '/register') return { path: '/register', query }
  if (!user && !to.meta.public) return { path: '/login', query }
  if (user && ['/login', '/register'].includes(to.path)) return localPath(to.query.next)
  if (user && to.meta.title === 'welcome') {
    if (!user.onboarding) return localPath(to.query.next)
    // Going back is fine, skipping ahead would leave steps open.
    const step = onboardingSteps.findIndex((s) => s === to.params.step)
    if (step < 0 || step > onboardingSteps.indexOf(user.onboarding))
      return { path: `/welcome/${user.onboarding}`, query: to.query, replace: true }
  }
})

function setTitle() {
  const { title } = router.currentRoute.value.meta
  document.title = title ? `${t(title)} · checkmate` : 'checkmate'
}
router.afterEach((to, from) => {
  // Pages without a title set the name of what they loaded, which must survive a change of only the query.
  if (to.meta.title || to.path !== from.path) setTitle()
})
watch(locale, () => {
  if (router.currentRoute.value.meta.title) setTitle()
})
