<template>
  <div id="app">
    <nav v-if="auth.token" class="navbar navbar-expand-xl navbar-dark shadow-lg modern-navbar">
      <div class="container">
        <router-link class="navbar-brand d-flex align-items-center gap-2 fw-bold" :to="homeLink">
          <div class="brand-icon">
            <i class="bi bi-mortarboard-fill"></i>
          </div>
          <div>
            <span class="brand-title">E-Learning</span>
            <small class="brand-subtitle">Spaced repetition</small>
          </div>
        </router-link>
        <!-- the topic every page shows -->
        <div v-if="subjects.length > 1" class="btn-group btn-group-sm subject-switch ms-lg-3 me-auto" role="group" aria-label="Topic">
          <button v-for="sb in subjects" :key="sb.id" type="button" class="btn"
            :class="sb.slug === subjectSlug ? 'btn-light fw-semibold' : 'btn-outline-light'" @click="chooseSubject(sb.slug)">
            {{ shortName(sb.slug, sb.name) }}
          </button>
        </div>
        <button class="navbar-toggler border-0" type="button" @click="navOpen = !navOpen"
          :aria-expanded="navOpen" aria-label="Toggle navigation">
          <span class="navbar-toggler-icon"></span>
        </button>
        <div class="collapse navbar-collapse" :class="{ show: navOpen }">
          <ul class="navbar-nav ms-auto align-items-xl-center gap-1 flex-wrap justify-content-end">
            <template v-for="l in links" :key="l.to">
              <!-- Practice: dropdown on desktop, plain list inside the collapsed menu on phones -->
              <li v-if="l.children" class="nav-item dropdown">
                <button type="button" class="nav-link nav-pill dropdown-toggle border-0 bg-transparent"
                  :class="{ active: isParentActive(l) }" :aria-expanded="openMenu === l.to" @click.stop="toggleMenu(l.to)">
                  <i :class="'bi ' + l.icon + ' me-1'"></i>{{ l.label }}
                </button>
                <ul class="dropdown-menu dropdown-menu-dark shadow" :class="{ show: openMenu === l.to }">
                  <li v-for="c in l.children" :key="c.to">
                    <router-link class="dropdown-item" :to="c.to" active-class="active" :exact-active-class="c.exact ? 'active' : ''">
                      <i :class="'bi ' + c.icon + ' me-2'"></i>{{ c.label }}
                    </router-link>
                  </li>
                </ul>
              </li>
              <li v-else class="nav-item">
                <router-link class="nav-link nav-pill" :to="l.to" active-class="active" :exact-active-class="l.exact ? 'active' : ''">
                  <i :class="'bi ' + l.icon + ' me-1'"></i>{{ l.label }}
                </router-link>
              </li>
            </template>
            <li class="nav-item ms-lg-2">
              <button class="btn btn-sm btn-outline-light rounded-pill" @click="signOut" :title="auth.user?.email">
                <i class="bi bi-box-arrow-right me-1"></i>Sign out
              </button>
            </li>
          </ul>
        </div>
      </div>
    </nav>

    <main class="container my-4">
      <StudyNudge v-if="auth.token" />
      <router-view v-slot="{ Component }">
        <transition name="page-fade" mode="out-in">
          <!-- key by path so switching topic (prefix changes, same component) remounts
               the page and it refetches for the new subject instead of keeping stale data -->
          <component :is="Component" :key="route.path" />
        </transition>
      </router-view>
    </main>

    <!-- floating word notes (every page, logged in) -->
    <NotesWidget v-if="auth.token && isEnglish" />

    <!-- floating Ask-AI chat (every page, logged in) -->
    <AskAiWidget v-if="auth.token" />

    <!-- floating quick course-notes (every page, logged in) -->
    <CourseNotesWidget v-if="auth.token" />

    <!-- app-wide audio player: keeps playing across page navigation -->
    <GlobalAudioPlayer v-if="auth.token" />
    <AudioLibraryPanel v-if="auth.token" />

    <footer class="modern-footer">
      <div class="container text-center">
        <div class="d-flex justify-content-center align-items-center gap-2 mb-2">
          <div class="brand-icon-sm">
            <i class="bi bi-mortarboard-fill"></i>
          </div>
          <span class="fw-semibold">E-Learning</span>
        </div>
        <p class="text-muted small mb-0">Vue 3 · Go · PostgreSQL · FSRS spaced repetition</p>
      </div>
    </footer>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { auth, logout } from './auth'
import NotesWidget from './components/NotesWidget.vue'
import AskAiWidget from './components/AskAiWidget.vue'
import CourseNotesWidget from './components/CourseNotesWidget.vue'
import GlobalAudioPlayer from './components/GlobalAudioPlayer.vue'
import AudioLibraryPanel from './components/AudioLibraryPanel.vue'
import { isEnglish, loadSubjects, setSubject, shortName, subjectOfDeck, subjects, subjectSlug } from './composables/useSubject'
import StudyNudge from './components/StudyNudge.vue'
import { disablePush, syncPush } from './composables/usePwa'
import { currentPrefix, PREFIX_TO_SUBJECT, SUBJECT_PREFIXES } from './router'

/** Strips the leading /eng, /pmp, /pentest or /aws segment, e.g. "/pentest/labs" -> "/labs". */
function stripPrefix(path: string): string {
  const m = /^\/(?:eng|pmp|pentest|aws)(\/.*)?$/.exec(path)
  return m ? (m[1] ?? '/') : path
}

const router = useRouter()
const route = useRoute()
const navOpen = ref(false)
const openMenu = ref('') // which dropdown (by its `to`) is open, '' = none
function toggleMenu(to: string) { openMenu.value = openMenu.value === to ? '' : to }
watch(() => route.fullPath, () => {
  navOpen.value = false
  openMenu.value = ''
})

interface NavLink { to: string; label: string; icon: string; exact?: boolean; children?: NavLink[] }
// Reading, Writing and the word practice are English only
const ENGLISH_ONLY = ['/reading', '/writing', '/practice/forgotten', '/practice/check']
// nav link targets are defined bare (e.g. "/review") below and prefixed here
// with the current topic ("/pentest/review") so router-link's own active-
// class matching, and isParentActive(), compare against the real route path
function withPrefix(to: string): string {
  if (to.startsWith('#')) return to
  return `/${currentPrefix()}${to === '/' ? '' : to}`
}
const homeLink = computed(() => withPrefix('/'))
const links = computed<NavLink[]>(() => {
  const base = allLinks.map((l) => ({
    ...l,
    to: withPrefix(l.to),
    children: l.children
      ? l.children.filter((c) => isEnglish.value || !ENGLISH_ONLY.includes(c.to)).map((c) => ({ ...c, to: withPrefix(c.to) }))
      : undefined,
  }))

  if (subjectSlug.value === 'pentest') {
    // Pentest's nav is reshaped around how the subject is actually used:
    // Labs and Cheat sheet are the pages opened constantly, so both go
    // top-level; "Practice" has nothing of its own for pentest (its Overview
    // page is just a Quiz card plus a Labs shortcut that duplicates the new
    // top-level Labs link), so it collapses to a plain "Quiz" link; "Browse"
    // (card search/admin tools) is used rarely enough to live in "More".
    const out: NavLink[] = []
    for (const l of base) {
      if (l.to === withPrefix('/practice')) {
        out.push({ to: withPrefix('/quiz'), label: 'Quiz', icon: 'bi-question-circle' })
        continue
      }
      if (l.to === withPrefix('/learn')) continue // moved into "More" below
      out.push(l)
      if (l.to === withPrefix('/review')) {
        out.push({ to: withPrefix('/labs'), label: 'Labs', icon: 'bi-terminal' })
        out.push({ to: withPrefix('/cheatsheet'), label: 'Cheat sheet', icon: 'bi-journal-text' })
        out.push({ to: withPrefix('/daily-lab'), label: 'Daily Lab', icon: 'bi-terminal-plus' })
        out.push({ to: withPrefix('/report'), label: 'Report', icon: 'bi-graph-up-arrow' })
      }
    }
    const more: NavLink = {
      to: '#more', label: 'More', icon: 'bi-grid-3x3-gap',
      children: [
        { to: withPrefix('/learn'), label: 'Browse', icon: 'bi-collection' },
        ...(auth.isAdmin ? [{ to: withPrefix('/courses'), label: 'Courses', icon: 'bi-mortarboard' }] : []),
      ],
    }
    const i = out.findIndex((l) => l.to === withPrefix('/devices'))
    return i >= 0 ? [...out.slice(0, i), more, ...out.slice(i)] : [...out, more]
  }

  // other subjects (English/PMP/AWS) keep the existing shape: Practice
  // dropdown, Browse top-level, "More" holding Cheat sheet (+ Courses, admin)
  const isPmp = subjectSlug.value === 'pmp'
  const isAws = subjectSlug.value === 'aws'
  const more: NavLink = {
    to: '#more', label: 'More', icon: 'bi-grid-3x3-gap',
    children: [
      // PMP and AWS surface Cheat sheet top-level (below), so keep it out of "More" there
      ...(isPmp || isAws ? [] : [{ to: withPrefix('/cheatsheet'), label: 'Cheat sheet', icon: 'bi-journal-text' }]),
      // English: download page for the Bilingual Flow (YouTube shadowing) browser extension
      ...(subjectSlug.value === 'english' ? [{ to: withPrefix('/extensions'), label: 'YouTube Shadowing', icon: 'bi-youtube' }] : []),
      ...(auth.isAdmin ? [{ to: withPrefix('/courses'), label: 'Courses', icon: 'bi-mortarboard' }] : []),
    ],
  }
  // PMP: Cheat sheet (holds the AI question generator) is opened constantly, so
  // it sits top-level next to Daily 20 and the difficult-client Roleplay.
  const extra: NavLink[] = isPmp
    ? [
        { to: withPrefix('/cheatsheet'), label: 'Cheat sheet', icon: 'bi-journal-text' },
        { to: withPrefix('/cases'), label: 'Case Study', icon: 'bi-journal-richtext' },
        { to: withPrefix('/daily'), label: 'Daily 20', icon: 'bi-calendar-check' },
        { to: withPrefix('/report'), label: 'Report', icon: 'bi-graph-up-arrow' },
        { to: withPrefix('/roleplay'), label: 'Roleplay', icon: 'bi-chat-quote' },
      ]
    : subjectSlug.value === 'english'
    ? [
        { to: withPrefix('/daily'), label: 'Daily 20', icon: 'bi-calendar-check' },
        { to: withPrefix('/speaking'), label: 'Daily Speaking', icon: 'bi-mic' },
        { to: withPrefix('/report'), label: 'Report', icon: 'bi-graph-up-arrow' },
      ]
    : isAws
    ? [
        { to: withPrefix('/cheatsheet'), label: 'Cheat sheet', icon: 'bi-journal-text' },
        { to: withPrefix('/daily'), label: 'Daily 20', icon: 'bi-calendar-check' },
        { to: withPrefix('/report'), label: 'Report', icon: 'bi-graph-up-arrow' },
      ]
    : []
  const i = base.findIndex((l) => l.to === withPrefix('/devices'))
  return i >= 0 ? [...base.slice(0, i), ...extra, more, ...base.slice(i)] : [...base, ...extra, more]
})

/** A dropdown parent is highlighted when the current route is one of its children. */
function isParentActive(l: NavLink): boolean {
  return (l.children ?? []).some((c) => route.path === c.to || route.path.startsWith(c.to + '/'))
}
const allLinks: NavLink[] = [
  { to: '/', label: 'Home', icon: 'bi-speedometer2', exact: true },
  { to: '/review', label: 'Study', icon: 'bi-arrow-repeat' },
  {
    to: '/practice', label: 'Practice', icon: 'bi-lightning-charge',
    children: [
      { to: '/practice', label: 'Overview', icon: 'bi-grid', exact: true },
      { to: '/quiz', label: 'Quiz', icon: 'bi-question-circle' },
      { to: '/reading', label: 'Reading & listening', icon: 'bi-book-half' },
      { to: '/writing', label: 'Writing', icon: 'bi-pencil' },
      { to: '/practice/forgotten', label: 'Forgotten words', icon: 'bi-translate' },
    ],
  },
  { to: '/learn', label: 'Browse', icon: 'bi-collection' },
  { to: '/devices', label: 'Settings', icon: 'bi-gear' },
]
// close any open dropdown when clicking elsewhere
function closeMenu() { openMenu.value = '' }
onMounted(() => document.addEventListener('click', closeMenu))
onUnmounted(() => document.removeEventListener('click', closeMenu))

async function signOut() {
  // no study reminders for this account on this device after signing out
  await Promise.race([disablePush().catch(() => {}), new Promise((r) => setTimeout(r, 2000))])
  logout()
  router.push('/login')
}

// ---------------------------------------------------------------- topic (English / PMP / Pentest / AWS)
// Each topic has its own URL prefix (/eng, /pmp, /pentest, /aws) so pages are
// shareable/bookmarkable per topic and the address bar always shows which
// one is open.
// Pages that exist only for certain topics; switching to a topic that lacks the
// current page drops to that topic's home instead of showing the wrong content.
const SUBJECT_ONLY_PAGES: Record<string, string[]> = { '/cases': ['pmp'], '/labs': ['pentest'], '/daily-lab': ['pentest'], '/daily': ['pmp', 'english', 'aws'], '/speaking': ['english'], '/extensions': ['english'] }
function pageAllowedForSubject(rest: string, slug: string): boolean {
  for (const p in SUBJECT_ONLY_PAGES) {
    if (rest === p || rest.startsWith(p + '/')) return SUBJECT_ONLY_PAGES[p].includes(slug)
  }
  return true
}
async function chooseSubject(slug: string) {
  if (slug === subjectSlug.value) return
  setSubject(slug)
  const prefix = SUBJECT_PREFIXES[slug] ?? 'eng'
  // same page, new topic's prefix; drop deck_id/subject_id query (belonged to the old topic)
  const rest = stripPrefix(route.path)
  let target = (!isEnglish.value && ENGLISH_ONLY.some((p) => rest.startsWith(p))) ? '/practice' : rest
  if (!pageAllowedForSubject(target, slug)) target = '/'
  router.push(`/${prefix}${target === '/' ? '' : target}`)
}

// a link into a deck or topic (/review?deck_id=5) switches to its topic, and
// keeps the URL's topic prefix in sync either way (prefix -> state, or
// state -> prefix when a deck/subject query overrides it)
async function followTopic() {
  if (!auth.token) return
  await loadSubjects()
  const prefixSlug = PREFIX_TO_SUBJECT[(route.params.subjectPrefix as string) || '']
  if (prefixSlug && prefixSlug !== subjectSlug.value) setSubject(prefixSlug)
  const sid = Number(route.query.subject_id) || 0
  const did = Number(route.query.deck_id) || 0
  const target = sid ? subjects.value.find((x) => x.id === sid) : did ? subjectOfDeck(did) : undefined
  if (target && target.slug !== subjectSlug.value) setSubject(target.slug)
  if (ENGLISH_ONLY.some((p) => stripPrefix(route.path).startsWith(p)) && !isEnglish.value && subjects.value.length) setSubject('english')
  const want = currentPrefix()
  if (route.params.subjectPrefix && route.params.subjectPrefix !== want) {
    const rest = stripPrefix(route.path)
    router.replace({ path: `/${want}${rest === '/' ? '' : rest}`, query: route.query })
  }
}
watch(() => route.fullPath, followTopic)
onMounted(followTopic)
watch(() => auth.token, (t) => { if (t) loadSubjects(true) })

// keep this device's reminder subscription fresh (browsers renew it now and then)
onMounted(() => { if (auth.token) syncPush() })
watch(() => auth.token, (t) => { if (t) syncPush() })
</script>

<style>
@import url("https://cdn.jsdelivr.net/npm/bootstrap-icons@1.11.1/font/bootstrap-icons.css");

#app {
  font-family: 'Inter', 'Segoe UI', system-ui, -apple-system, sans-serif;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
  background: #f8fafc;
}

main {
  flex: 1;
}

/* One consistent content width across every page. Bootstrap's .container steps
   up to 1140/1320px at xl/xxl, which made list pages wide and single-column
   pages (studying, forms) look narrow and mismatched. Cap it so navbar, footer
   and every page share the same frame on desktops; smaller breakpoints keep the
   responsive container width. */
@media (min-width: 1200px) {
  .container {
    max-width: 1120px;
  }
}

/* ========== MODERN NAVBAR ========== */
.modern-navbar {
  background: linear-gradient(135deg, #1a1a2e 0%, #16213e 50%, #0f3460 100%);
  padding: 0.5rem 0;
  border-bottom: 3px solid transparent;
  border-image: linear-gradient(90deg, #e94560, #f5a623, #7b2ff7, #00d2ff) 1;
}

.modern-navbar::after {
  content: '';
  position: absolute;
  bottom: 0;
  left: 0;
  right: 0;
  height: 1px;
  background: rgba(255,255,255,0.1);
}

.brand-icon {
  width: 42px;
  height: 42px;
  background: linear-gradient(135deg, #f5a623, #e94560);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  color: white;
  box-shadow: 0 4px 15px rgba(233,69,96,0.3);
}

.brand-title {
  display: block;
  font-size: 1.3rem;
  line-height: 1.2;
  letter-spacing: -0.5px;
  background: linear-gradient(90deg, #fff, #e0e7ff);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.brand-subtitle {
  display: block;
  font-size: 0.65rem;
  color: #f5a623;
  letter-spacing: 2px;
  text-transform: uppercase;
  font-weight: 600;
}

/* Nav Pills */
.subject-switch { background: rgba(255,255,255,0.08); border-radius: 50px; padding: 2px; flex-wrap: wrap; }
.subject-switch .btn { border-radius: 50px; padding: 0.2rem 0.8rem; font-size: 0.82rem; border: 0; }
.subject-switch .btn-outline-light { color: rgba(255,255,255,0.75); }
.subject-switch .btn-outline-light:hover { background: rgba(255,255,255,0.12); color: #fff; }
.navbar-nav { flex-wrap: wrap; row-gap: 0.25rem; }
.nav-pill {
  border-radius: 50px !important;
  padding: 0.35rem 0.6rem !important;
  margin: 0 1px;
  font-size: 0.8rem;
  white-space: nowrap;
  color: rgba(255,255,255,0.7) !important;
  transition: all 0.2s cubic-bezier(0.4, 0, 0.2, 1);
  position: relative;
  overflow: hidden;
}

.nav-pill::before {
  content: '';
  position: absolute;
  inset: 0;
  border-radius: 50px;
  background: rgba(255,255,255,0.08);
  opacity: 0;
  transition: opacity 0.3s;
}

.nav-pill:hover::before {
  opacity: 1;
}

.nav-pill:hover {
  color: white !important;
  transform: translateY(-1px);
}

.nav-pill.active {
  background: linear-gradient(135deg, rgba(233,69,96,0.3), rgba(123,47,247,0.3)) !important;
  color: white !important;
  box-shadow: 0 2px 12px rgba(233,69,96,0.2);
  border: 1px solid rgba(255,255,255,0.15);
}

/* ========== PAGE TRANSITIONS ========== */
.page-fade-enter-active,
.page-fade-leave-active {
  transition: all 0.25s ease;
}

.page-fade-enter-from {
  opacity: 0;
  transform: translateY(10px);
}

.page-fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}

/* ========== MODERN FOOTER ========== */
.modern-footer {
  background: linear-gradient(135deg, #1a1a2e, #16213e);
  padding: 1.5rem 0;
  margin-top: 3rem;
  border-top: 1px solid rgba(255,255,255,0.05);
}

.brand-icon-sm {
  width: 28px;
  height: 28px;
  background: linear-gradient(135deg, #f5a623, #e94560);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 0.9rem;
  color: white;
}

.modern-footer span {
  color: rgba(255,255,255,0.7);
}

/* ========== GLOBAL CARD STYLE ========== */
.card {
  border-radius: 16px !important;
  transition: all 0.3s ease;
}

.card.hoverable:hover {
  transform: translateY(-3px);
  box-shadow: 0 12px 40px rgba(0,0,0,0.1) !important;
}

/* ========== RESPONSIVE ========== */
@media (max-width: 768px) {
  .brand-title {
    font-size: 1.1rem;
  }
  .nav-pill {
    padding: 0.5rem 1rem !important;
    margin: 2px 0;
  }
}
</style>
