<template>
  <div>
    <div class="mb-3">
      <h2 class="fw-bold mb-0"><i class="bi bi-mic"></i> Daily Speaking</h2>
      <small class="text-muted">Podcast song ngữ mỗi ngày: nghe tình huống đời sống, hiểu ngữ cảnh rồi nhắc lại theo. HOST đọc giọng Việt, A và B đọc giọng Anh.</small>
    </div>

    <div v-if="err" class="alert alert-danger py-2 small d-flex justify-content-between align-items-center">
      <span>{{ err }}</span>
      <button class="btn-close btn-sm" aria-label="Đóng" @click="err = ''"></button>
    </div>
    <div v-if="info" class="alert alert-info py-2 small d-flex justify-content-between align-items-center">
      <span>{{ info }}</span>
      <button class="btn-close btn-sm" aria-label="Đóng" @click="info = ''"></button>
    </div>

    <div class="row g-3">
      <!-- left: new episode + saved episodes -->
      <div class="col-12 col-lg-4">
        <div class="card border-0 shadow-sm mb-3">
          <div class="card-body">
            <h6 class="fw-bold mb-2">Tập mới</h6>
            <label class="form-label small mb-1" for="sp-topic">Chủ đề (để trống: tự chọn theo thứ trong tuần)</label>
            <input id="sp-topic" v-model="topic" class="form-control mb-2" maxlength="300" placeholder="vd: deploy lỗi lúc 5h chiều" :disabled="generating" />
            <div class="d-flex flex-wrap gap-1 mb-3">
              <button v-for="p in presets" :key="p" type="button" class="btn btn-sm btn-outline-secondary" :disabled="generating" @click="topic = p">{{ p }}</button>
            </div>
            <button class="btn btn-primary w-100 mb-2" :disabled="generating || !aiOn" @click="generate">
              <span v-if="generating"><span class="spinner-border spinner-border-sm me-1"></span> AI đang viết kịch bản (khoảng 1 phút)…</span>
              <span v-else><i class="bi bi-stars"></i> AI viết tập mới</span>
            </button>
            <p v-if="!aiOn" class="small text-muted mb-2">AI chưa được cấu hình trên server. Bạn vẫn có thể dán kịch bản từ AI khác.</p>
            <div class="d-flex gap-2">
              <button class="btn btn-outline-primary btn-sm flex-fill" @click="pasteOpen = !pasteOpen"><i class="bi bi-clipboard-plus"></i> Dán kịch bản</button>
              <button class="btn btn-outline-secondary btn-sm flex-fill" @click="togglePrompt"><i class="bi bi-chat-square-text"></i> Prompt</button>
            </div>

            <div v-if="pasteOpen" class="mt-3">
              <textarea v-model="pasteText" class="form-control form-control-sm mb-2 mono" rows="8" placeholder="Dán nguyên câu trả lời của AI (có HOST:, A:, B:)…"></textarea>
              <button class="btn btn-sm btn-primary" :disabled="saving || !pasteText.trim()" @click="savePaste">
                <span v-if="saving" class="spinner-border spinner-border-sm me-1"></span>Lưu và nghe
              </button>
            </div>

            <div v-if="promptOpen" class="mt-3">
              <div class="small text-muted mb-1">Copy prompt này sang ChatGPT, Gemini hoặc Claude, ghi chủ đề ở dòng cuối, rồi dán kết quả vào "Dán kịch bản".</div>
              <pre class="prompt small mb-2">{{ promptText || 'Đang tải…' }}</pre>
              <button class="btn btn-sm btn-outline-secondary" :disabled="!promptText" @click="copyPrompt">
                <i class="bi" :class="copied ? 'bi-check2' : 'bi-copy'"></i> {{ copied ? 'Đã copy' : 'Copy prompt' }}
              </button>
            </div>
          </div>
        </div>

        <div class="card border-0 shadow-sm">
          <div class="card-body">
            <h6 class="fw-bold mb-2">Các tập đã lưu <span class="text-muted fw-normal small">({{ episodes.length }})</span></h6>
            <div v-if="listLoading" class="text-center py-3"><div class="spinner-border spinner-border-sm text-primary"></div></div>
            <p v-else-if="!episodes.length" class="small text-muted mb-0">Chưa có tập nào. Bấm "AI viết tập mới" để bắt đầu.</p>
            <div v-else class="list-group list-group-flush ep-list">
              <div v-for="e in episodes" :key="e.id" class="list-group-item list-group-item-action px-2 ep" :class="{ active: current?.id === e.id }" role="button" tabindex="0"
                @click="open(e.id)" @keydown.enter="open(e.id)">
                <div class="d-flex justify-content-between align-items-start gap-2">
                  <div class="min-w-0">
                    <div class="fw-semibold text-truncate">Tập {{ e.episode }} · {{ e.title }}</div>
                    <div class="small" :class="current?.id === e.id ? 'text-white-50' : 'text-muted'">
                      {{ fmtDate(e.created_at) }}
                      <span v-if="e.done" class="badge bg-success ms-1">Đã nghe hết</span>
                      <span v-else-if="e.pos > 0" class="badge bg-warning text-dark ms-1">Đang nghe</span>
                    </div>
                  </div>
                  <button class="btn btn-sm btn-link p-0" :class="current?.id === e.id ? 'text-white' : 'text-danger'" aria-label="Xoá tập" @click.stop="remove(e)">
                    <i class="bi bi-trash"></i>
                  </button>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- right: player -->
      <div class="col-12 col-lg-8">
        <div v-if="openLoading" class="text-center py-5"><div class="spinner-border text-primary"></div></div>
        <div v-else-if="!current" class="card border-0 shadow-sm">
          <div class="card-body text-center text-muted py-5">
            <i class="bi bi-headphones fs-1 d-block mb-2"></i>
            Chọn một tập bên trái hoặc tạo tập mới để bắt đầu nghe.
          </div>
        </div>
        <template v-else>
          <div class="player rounded-4 p-3 p-md-4 mb-3">
            <div class="d-flex justify-content-between align-items-center mb-2 gap-2">
              <div class="small opacity-75 text-truncate">Tập {{ current.episode }} · {{ current.title }}</div>
              <div class="small opacity-75 text-nowrap">{{ lineNo }} / {{ parsed.lines.length }}</div>
            </div>
            <template v-if="currentLine">
              <span class="who" :class="'who-' + currentLine.who.toLowerCase()">{{ whoLabel(currentLine) }}</span>
              <div class="now mt-2">
                <template v-for="(p, i) in currentLine.parts" :key="i">
                  <span :class="{ en: p.lang === 'en' && currentLine?.who === 'HOST' }">{{ p.text }}</span>{{ ' ' }}
                </template>
              </div>
            </template>
            <div v-else class="now mt-2">Kịch bản này không có dòng nào đọc được (cần các dòng bắt đầu bằng HOST:, A: hoặc B:).</div>
            <div class="progress my-3" style="height: 6px"><div class="progress-bar bg-warning" :style="{ width: pct + '%' }"></div></div>
            <div class="d-flex flex-wrap gap-2 align-items-center">
              <button class="btn btn-warning fw-bold px-4" :disabled="!parsed.lines.length" @click="togglePlay">
                <span v-if="loadingAudio" class="spinner-border spinner-border-sm me-1"></span>
                <i v-else class="bi" :class="playing ? 'bi-pause-fill' : 'bi-play-fill'"></i> {{ playing ? 'Tạm dừng' : 'Phát' }}
              </button>
              <button class="btn btn-ctl" aria-label="Câu trước" @click="step(-1)"><i class="bi bi-skip-backward-fill"></i></button>
              <button class="btn btn-ctl" aria-label="Đọc lại câu này" @click="jump(idx)"><i class="bi bi-arrow-repeat"></i></button>
              <button class="btn btn-ctl" aria-label="Câu sau" @click="step(1)"><i class="bi bi-skip-forward-fill"></i></button>
              <select v-model.number="speed" class="form-select form-select-sm w-auto sel" aria-label="Tốc độ">
                <option :value="0.75">0.75×</option><option :value="0.9">0.9×</option><option :value="1">1×</option><option :value="1.15">1.15×</option><option :value="1.3">1.3×</option>
              </select>
              <div class="form-check form-switch m-0 ms-1">
                <input id="sp-en" v-model="enOnly" class="form-check-input" type="checkbox" />
                <label class="form-check-label small" for="sp-en">Chỉ tiếng Anh</label>
              </div>
            </div>
            <div class="d-flex flex-wrap gap-3 align-items-center mt-2 small opacity-75">
              <label class="d-flex align-items-center gap-1">Giọng đọc
                <select v-model="engine" class="form-select form-select-sm w-auto sel">
                  <option value="server" :disabled="!ttsOn">Máy chủ (Edge Neural)</option>
                  <option value="browser">Trình duyệt</option>
                </select>
              </label>
              <span v-if="engine === 'browser' && !browserVi">Máy này chưa có giọng tiếng Việt: dòng HOST chỉ hiện chữ.</span>
            </div>
          </div>

          <ul class="nav nav-tabs mb-2">
            <li class="nav-item"><button class="nav-link" :class="{ active: tab === 'script' }" @click="tab = 'script'">Kịch bản</button></li>
            <li class="nav-item"><button class="nav-link" :class="{ active: tab === 'vocab' }" :disabled="!parsed.vocabMd" @click="tab = 'vocab'">Từ mới</button></li>
            <li class="nav-item"><button class="nav-link" :class="{ active: tab === 'keys' }" :disabled="!parsed.keySentences.length" @click="tab = 'keys'">6 câu chính</button></li>
          </ul>

          <div v-show="tab === 'script'" ref="scriptBox" class="script card border-0 shadow-sm p-2">
            <template v-for="(it, i) in parsed.items" :key="i">
              <div v-if="it.kind === 'section'" class="sec">{{ it.title }}</div>
              <div v-else class="ln" :class="{ cur: lineIndexOf(i) === idx, host: it.who === 'HOST' }" :data-item="i" role="button" tabindex="0"
                @click="jump(lineIndexOf(i))" @keydown.enter="jump(lineIndexOf(i))">
                <span class="tag" :class="'who-' + it.who.toLowerCase()">{{ it.who }}{{ it.slow ? ' · chậm' : '' }}</span>
                <span class="txt">
                  <template v-for="(p, j) in it.parts" :key="j"><span :class="{ en: p.lang === 'en' && it.who === 'HOST' }">{{ p.text }}</span>{{ ' ' }}</template>
                </span>
              </div>
            </template>
          </div>
          <div v-show="tab === 'vocab'" class="card border-0 shadow-sm p-3 md" v-html="vocabHtml"></div>
          <div v-show="tab === 'keys'" class="card border-0 shadow-sm p-3">
            <ol class="mb-0">
              <li v-for="(k, i) in parsed.keySentences" :key="i" class="mb-2 d-flex justify-content-between gap-2">
                <span>{{ k }}</span>
                <button class="btn btn-sm btn-outline-secondary py-0" aria-label="Nghe câu này" @click="sayOnce(k)"><i class="bi bi-volume-up"></i></button>
              </li>
            </ol>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { api, errorMessage } from '../api'
import { chunkText, parseScript, type Line, type ParsedScript } from '../utils/speakingScript'
import { renderMarkdown } from '../utils/markdown'

interface EpisodeMeta {
  id: number; episode: number; title: string; topic: string; source: string
  pos: number; done: boolean; created_at: string; updated_at: string
}
interface Episode extends EpisodeMeta { script: string }

const presets = ['Đi làm, họp, standup', 'DevOps: deploy, lỗi hệ thống', 'Đời sống: ăn uống, mua sắm', 'Helpdesk: giải thích cho người không rành', 'Cảm xúc, than thở', 'Đi chơi cuối tuần']

const err = ref('')
const info = ref('')
const aiOn = ref(true)
const ttsOn = ref(true)
const episodes = ref<EpisodeMeta[]>([])
const listLoading = ref(true)
const openLoading = ref(false)
const current = ref<Episode | null>(null)
const parsed = ref<ParsedScript>(parseScript(''))
const idx = ref(0)
const tab = ref<'script' | 'vocab' | 'keys'>('script')
const topic = ref('')
const generating = ref(false)
const pasteOpen = ref(false)
const pasteText = ref('')
const saving = ref(false)
const promptOpen = ref(false)
const promptText = ref('')
const copied = ref(false)
const scriptBox = ref<HTMLElement | null>(null)

// ---------------------------------------------------------------- settings (kept on this browser)
function loadPref<T>(k: string, d: T): T {
  try { const v = localStorage.getItem('speaking.' + k); return v == null ? d : (JSON.parse(v) as T) } catch { return d }
}
function savePref(k: string, v: unknown) { try { localStorage.setItem('speaking.' + k, JSON.stringify(v)) } catch { /* private mode */ } }
const speed = ref<number>(loadPref('speed', 1))
const enOnly = ref<boolean>(loadPref('enOnly', false))
const engine = ref<'server' | 'browser'>(loadPref('engine', 'server'))
watch(speed, (v) => { savePref('speed', v); audio.playbackRate = v })
watch(enOnly, (v) => savePref('enOnly', v))
watch(engine, (v) => { savePref('engine', v); if (playing.value) { stopAudio(); start() } })

// ---------------------------------------------------------------- derived
const currentLine = computed<Line | null>(() => {
  const i = parsed.value.lines[idx.value]
  const it = i == null ? null : parsed.value.items[i]
  return it && it.kind === 'line' ? it : null
})
const lineNo = computed(() => (parsed.value.lines.length ? idx.value + 1 : 0))
const pct = computed(() => (parsed.value.lines.length ? ((idx.value + 1) / parsed.value.lines.length) * 100 : 0))
const vocabHtml = computed(() => renderMarkdown(parsed.value.vocabMd))
const itemToLine = computed(() => {
  const m = new Map<number, number>()
  parsed.value.lines.forEach((itemIdx, lineIdx) => m.set(itemIdx, lineIdx))
  return m
})
function lineIndexOf(itemIdx: number): number { return itemToLine.value.get(itemIdx) ?? -1 }
function lineAt(i: number): Line | null {
  const it = parsed.value.items[parsed.value.lines[i]]
  return it && it.kind === 'line' ? it : null
}
function whoLabel(l: Line): string {
  if (l.who === 'HOST') return 'HOST · tiếng Việt'
  return `${l.who === 'A' ? 'A · nam' : 'B · nữ'} · English${l.slow ? ' · chậm' : ''}`
}
function fmtDate(s: string): string {
  const d = new Date(s)
  return isNaN(d.getTime()) ? '' : d.toLocaleDateString('vi-VN', { weekday: 'short', day: '2-digit', month: '2-digit' })
}

// ---------------------------------------------------------------- API
async function loadList() {
  listLoading.value = true
  try {
    const { data } = await api.get<{ episodes: EpisodeMeta[] }>('/speaking')
    episodes.value = data.episodes ?? []
  } catch (e) { err.value = errorMessage(e) } finally { listLoading.value = false }
}

async function open(id: number) {
  if (current.value?.id === id) return
  stop()
  await flushProgress()
  openLoading.value = true
  err.value = ''
  try {
    const { data } = await api.get<Episode>(`/speaking/${id}`)
    show(data)
  } catch (e) { err.value = errorMessage(e) } finally { openLoading.value = false }
}

function show(e: Episode) {
  current.value = e
  parsed.value = parseScript(e.script)
  idx.value = e.done ? 0 : Math.min(Math.max(e.pos, 0), Math.max(parsed.value.lines.length - 1, 0))
  savedPos = idx.value
  tab.value = 'script'
  try { localStorage.setItem('speaking.last', String(e.id)) } catch { /* ignore */ }
  nextTick(() => scrollToCurrent('auto'))
  if (e.pos > 0 && !e.done) info.value = `Tiếp tục từ câu ${idx.value + 1}. Bấm Phát để nghe tiếp.`
}

async function generate() {
  generating.value = true
  err.value = ''
  info.value = ''
  stop()
  try {
    const { data } = await api.post<Episode>('/speaking/generate', { topic: topic.value.trim(), weekday: new Date().getDay() })
    topic.value = ''
    await loadList()
    show(data)
  } catch (e) { err.value = errorMessage(e) } finally { generating.value = false }
}

async function savePaste() {
  saving.value = true
  err.value = ''
  stop()
  try {
    const { data } = await api.post<Episode>('/speaking', { script: pasteText.value })
    if (!parseScript(data.script).lines.length) info.value = 'Đã lưu, nhưng không tìm thấy dòng nào bắt đầu bằng HOST:, A: hoặc B:. Kiểm tra lại định dạng kịch bản.'
    pasteText.value = ''
    pasteOpen.value = false
    await loadList()
    show(data)
  } catch (e) { err.value = errorMessage(e) } finally { saving.value = false }
}

async function remove(e: EpisodeMeta) {
  if (!window.confirm(`Xoá "Tập ${e.episode} · ${e.title}"? Không khôi phục được.`)) return
  try {
    await api.delete(`/speaking/${e.id}`)
    if (current.value?.id === e.id) { stop(); current.value = null; parsed.value = parseScript('') }
    episodes.value = episodes.value.filter((x) => x.id !== e.id)
  } catch (x) { err.value = errorMessage(x) }
}

async function togglePrompt() {
  promptOpen.value = !promptOpen.value
  if (promptOpen.value && !promptText.value) {
    try { const { data } = await api.get<{ prompt: string }>('/speaking-prompt'); promptText.value = data.prompt } catch (e) { err.value = errorMessage(e) }
  }
}
async function copyPrompt() {
  try { await navigator.clipboard.writeText(promptText.value); copied.value = true; setTimeout(() => (copied.value = false), 2000) } catch { err.value = 'Không copy được, hãy bôi đen và copy thủ công.' }
}

// ---------------------------------------------------------------- progress (saved on the server)
let savedPos = 0
let saveTimer: ReturnType<typeof setTimeout> | null = null
function patchProgress(body: { pos?: number; done?: boolean }) {
  const e = current.value
  if (!e) return Promise.resolve()
  const meta = episodes.value.find((x) => x.id === e.id)
  if (body.pos != null) { e.pos = body.pos; if (meta) meta.pos = body.pos }
  if (body.done != null) { e.done = body.done; if (meta) meta.done = body.done }
  return api.patch(`/speaking/${e.id}`, body).catch(() => { /* retried on the next change */ })
}
watch(idx, (v) => {
  if (!current.value || v === savedPos) return
  if (saveTimer) clearTimeout(saveTimer)
  saveTimer = setTimeout(() => { savedPos = v; patchProgress({ pos: v }) }, 1500)
})
async function flushProgress() {
  if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
  if (current.value && idx.value !== savedPos) { savedPos = idx.value; await patchProgress({ pos: idx.value }) }
}

// ---------------------------------------------------------------- audio
type VoiceKey = 'host' | 'host_en' | 'a' | 'b'
interface Chunk { v: VoiceKey; lang: 'vi' | 'en'; text: string }

const audio = new Audio()
audio.preload = 'auto'
const playing = ref(false)
const loadingAudio = ref(false)
let token = 0
let wake: (() => void) | null = null
const urls = new Map<string, string>()
const inflight = new Map<string, Promise<string>>()

function chunksOf(l: Line): Chunk[] {
  const out: Chunk[] = []
  for (const p of l.parts) {
    const v: VoiceKey = l.who === 'A' ? 'a' : l.who === 'B' ? 'b' : p.lang === 'en' ? 'host_en' : 'host'
    for (const t of chunkText(p.text)) out.push({ v, lang: p.lang, text: t })
  }
  return out
}

function audioUrl(c: Chunk): Promise<string> {
  const k = c.v + '|' + c.text
  const have = urls.get(k)
  if (have) return Promise.resolve(have)
  const busy = inflight.get(k)
  if (busy) return busy
  const p = api.get('/speaking-tts', { params: { v: c.v, text: c.text }, responseType: 'blob', timeout: 45_000 })
    .then((res) => {
      const u = URL.createObjectURL(res.data as Blob)
      urls.set(k, u)
      if (urls.size > 400) { const [first] = urls; URL.revokeObjectURL(first[1]); urls.delete(first[0]) }
      return u
    })
    .finally(() => inflight.delete(k))
  inflight.set(k, p)
  return p
}

function prefetch(from: number) {
  if (engine.value !== 'server') return
  for (let i = from; i < Math.min(from + 3, parsed.value.lines.length); i++) {
    const l = lineAt(i)
    if (l && !(enOnly.value && l.who === 'HOST')) chunksOf(l).forEach((c) => audioUrl(c).catch(() => {}))
  }
}

function waitEnd(): Promise<void> {
  return new Promise((res) => {
    const done = () => { audio.onended = null; audio.onerror = null; wake = null; res() }
    audio.onended = done
    audio.onerror = done
    wake = done
  })
}

async function playServer(c: Chunk, slow: boolean, my: number) {
  loadingAudio.value = !urls.has(c.v + '|' + c.text)
  const u = await audioUrl(c).finally(() => { loadingAudio.value = false })
  if (my !== token) return
  audio.src = u
  audio.playbackRate = speed.value * (slow ? 0.75 : 1)
  const end = waitEnd()
  await audio.play()
  await end
}

// browser voices (fallback, or by choice)
const browserVi = ref(true)
let voices: SpeechSynthesisVoice[] = []
function loadVoices() {
  if (typeof speechSynthesis === 'undefined') { browserVi.value = false; return }
  voices = speechSynthesis.getVoices()
  browserVi.value = voices.some((v) => v.lang.toLowerCase().startsWith('vi'))
}
function pickVoice(c: Chunk): SpeechSynthesisVoice | null {
  if (c.lang === 'vi') return voices.find((v) => v.lang.toLowerCase().startsWith('vi')) ?? null
  const en = voices.filter((v) => v.lang.toLowerCase().startsWith('en'))
  const rank = (v: SpeechSynthesisVoice) => (/natural|neural|online|premium|enhanced/i.test(v.name) ? 0 : 1) + (/en[-_]us/i.test(v.lang) ? 0 : 1)
  en.sort((a, b) => rank(a) - rank(b))
  const male = en.find((v) => /\b(male|guy|david|mark|alex|daniel|andrew|brian|christopher|eric|fred|aaron)\b/i.test(v.name) && !/female/i.test(v.name))
  const female = en.find((v) => /female|aria|jenny|samantha|zira|susan|ava|emma|michelle|karen|victoria|allison/i.test(v.name))
  if (c.v === 'a') return male ?? en[0] ?? null
  if (c.v === 'b') return female ?? en.find((v) => v !== male) ?? en[0] ?? null
  return female ?? en[0] ?? null
}
function playBrowser(c: Chunk, slow: boolean, my: number): Promise<void> {
  return new Promise((res) => {
    if (typeof speechSynthesis === 'undefined' || my !== token) return res()
    const v = pickVoice(c)
    if (!v && c.lang === 'vi') { const t = setTimeout(res, Math.max(1200, c.text.length * 60)); wake = () => { clearTimeout(t); res() }; return }
    const u = new SpeechSynthesisUtterance(c.text)
    if (v) { u.voice = v; u.lang = v.lang } else u.lang = c.lang === 'vi' ? 'vi-VN' : 'en-US'
    u.rate = speed.value * (slow ? 0.75 : 1)
    u.onend = () => res()
    u.onerror = () => res()
    wake = () => res()
    speechSynthesis.speak(u)
  })
}

const sleep = (ms: number) => new Promise<void>((r) => { const t = setTimeout(r, ms); wake = () => { clearTimeout(t); r() } })

function nextIndex(from: number, dir = 1): number {
  for (let i = from + dir; i >= 0 && i < parsed.value.lines.length; i += dir) {
    const l = lineAt(i)
    if (l && !(enOnly.value && l.who === 'HOST')) return i
  }
  return -1
}

async function run() {
  const my = ++token
  let l = lineAt(idx.value)
  if (l && enOnly.value && l.who === 'HOST') { const n = nextIndex(idx.value); if (n < 0) { finish(); return } idx.value = n }
  while (playing.value && my === token) {
    l = lineAt(idx.value)
    if (!l) break
    scrollToCurrent()
    prefetch(idx.value + 1)
    try {
      for (const c of chunksOf(l)) {
        if (my !== token) return
        if (engine.value === 'server') await playServer(c, l.slow, my)
        else await playBrowser(c, l.slow, my)
      }
    } catch (e) {
      if (my !== token) return
      if ((e as { name?: string }).name === 'NotAllowedError') {
        // the browser blocked playback that did not start from a click
        playing.value = false
        info.value = 'Trình duyệt chặn tự phát âm thanh. Bấm Phát để nghe tiếp.'
        return
      }
      const ax = e as { isAxiosError?: boolean; response?: { status?: number } }
      const status = ax.response?.status
      if (engine.value === 'server' && ax.isAxiosError && (status === 503 || status === 502 || !status)) {
        if (status === 503) ttsOn.value = false
        info.value = 'Giọng máy chủ đang lỗi, chuyển sang giọng của trình duyệt.'
        engine.value = 'browser' // the watcher restarts playback
        return
      }
      err.value = 'Không phát được câu này: ' + errorMessage(e)
    }
    if (my !== token || !playing.value) return
    await sleep(l.who === 'HOST' ? 300 : 650)
    if (my !== token || !playing.value) return
    const n = nextIndex(idx.value)
    if (n < 0) { finish(); return }
    idx.value = n
  }
}

function finish() {
  stop()
  idx.value = 0
  savedPos = 0
  if (saveTimer) { clearTimeout(saveTimer); saveTimer = null }
  patchProgress({ pos: 0, done: true })
  info.value = 'Hết tập. Nghe lại lần nữa và nhắc theo, hoặc tạo tập mới cho ngày mai.'
}

// a short silent WAV, played inside the click so iOS lets later audio play
function silentWav(): string {
  const n = 800
  const b = new Uint8Array(44 + n * 2)
  const dv = new DataView(b.buffer)
  const w = (o: number, s: string) => { for (let i = 0; i < s.length; i++) b[o + i] = s.charCodeAt(i) }
  w(0, 'RIFF'); dv.setUint32(4, 36 + n * 2, true); w(8, 'WAVE'); w(12, 'fmt ')
  dv.setUint32(16, 16, true); dv.setUint16(20, 1, true); dv.setUint16(22, 1, true)
  dv.setUint32(24, 16000, true); dv.setUint32(28, 32000, true); dv.setUint16(32, 2, true); dv.setUint16(34, 16, true)
  w(36, 'data'); dv.setUint32(40, n * 2, true)
  let s = ''
  b.forEach((x) => { s += String.fromCharCode(x) })
  return 'data:audio/wav;base64,' + btoa(s)
}
const SILENT = silentWav()

function stopAudio() {
  token++
  audio.pause()
  try { if (typeof speechSynthesis !== 'undefined') speechSynthesis.cancel() } catch { /* ignore */ }
  const w = wake
  wake = null
  w?.()
  loadingAudio.value = false
}
function stop() {
  playing.value = false
  stopAudio()
  flushProgress()
}
function start() {
  if (!parsed.value.lines.length) return
  if (engine.value === 'server') { audio.src = SILENT; audio.play().catch(() => {}) }
  else loadVoices()
  playing.value = true
  setMediaSession()
  run()
}
function togglePlay() { if (playing.value) stop(); else { info.value = ''; start() } }
function jump(i: number) {
  if (i < 0 || i >= parsed.value.lines.length) return
  stopAudio()
  idx.value = i
  playing.value = true
  if (engine.value === 'server') { audio.src = SILENT; audio.play().catch(() => {}) }
  run()
}
function step(dir: number) { const n = nextIndex(idx.value, dir); if (n >= 0) jump(n) }

async function sayOnce(text: string) {
  stop()
  const c: Chunk = { v: 'a', lang: 'en', text }
  const my = ++token
  try { if (engine.value === 'server') await playServer(c, true, my); else { loadVoices(); await playBrowser(c, true, my) } } catch (e) { err.value = errorMessage(e) }
}

function scrollToCurrent(behavior: ScrollBehavior = 'smooth') {
  const box = scriptBox.value
  const el = box?.querySelector<HTMLElement>(`[data-item="${parsed.value.lines[idx.value]}"]`)
  if (box && el) box.scrollTo({ top: el.offsetTop - box.clientHeight / 3, behavior })
}
function setMediaSession() {
  if (!('mediaSession' in navigator) || !current.value) return
  try {
    navigator.mediaSession.metadata = new MediaMetadata({ title: `Tập ${current.value.episode}: ${current.value.title}`, artist: 'Daily Speaking' })
    navigator.mediaSession.setActionHandler('play', () => { if (!playing.value) start() })
    navigator.mediaSession.setActionHandler('pause', () => stop())
    navigator.mediaSession.setActionHandler('nexttrack', () => step(1))
    navigator.mediaSession.setActionHandler('previoustrack', () => step(-1))
  } catch { /* not supported */ }
}

function onKey(e: KeyboardEvent) {
  const t = e.target as HTMLElement
  if (!current.value || t.closest('input, textarea, select, button, [contenteditable]')) return
  if (e.code === 'Space') { e.preventDefault(); togglePlay() }
  else if (e.key === 'ArrowRight') step(1)
  else if (e.key === 'ArrowLeft') step(-1)
}
function onHide() { if (document.visibilityState === 'hidden') flushProgress() }

onMounted(async () => {
  loadVoices()
  if (typeof speechSynthesis !== 'undefined') speechSynthesis.onvoiceschanged = loadVoices
  document.addEventListener('keydown', onKey)
  document.addEventListener('visibilitychange', onHide)
  api.get<{ ai: boolean; tts: boolean }>('/speaking-prompt').then(({ data }) => {
    aiOn.value = data.ai
    ttsOn.value = data.tts
    if (!data.tts) engine.value = 'browser'
  }).catch(() => {})
  await loadList()
  let last = 0
  try { last = Number(localStorage.getItem('speaking.last')) || 0 } catch { /* ignore */ }
  const pick = episodes.value.find((e) => e.id === last) ?? episodes.value[0]
  if (pick) await open(pick.id)
})
onBeforeUnmount(() => {
  stop()
  document.removeEventListener('keydown', onKey)
  document.removeEventListener('visibilitychange', onHide)
  if (typeof speechSynthesis !== 'undefined') speechSynthesis.onvoiceschanged = null
  urls.forEach((u) => URL.revokeObjectURL(u))
  urls.clear()
})
</script>

<style scoped>
.player { background: #1e293b; color: #f8fafc; }
.now { font-size: clamp(1.15rem, 2.6vw, 1.6rem); line-height: 1.35; font-weight: 600; min-height: 3.2em; }
.now .en, .txt .en { color: #f59e0b; font-weight: 600; }
.ln .txt .en { color: #b45309; }
.who { display: inline-block; font-size: 0.75rem; font-weight: 700; padding: 0.2rem 0.65rem; border-radius: 99px; }
.who-host { background: #fbbf24; color: #1e293b; }
.who-a { background: #3b82f6; color: #fff; }
.who-b { background: #ec4899; color: #fff; }
.btn-ctl { background: rgba(255, 255, 255, 0.12); color: #fff; min-width: 44px; }
.btn-ctl:hover { background: rgba(255, 255, 255, 0.22); color: #fff; }
.sel { background-color: rgba(255, 255, 255, 0.12); color: #fff; border-color: transparent; }
.sel option { color: #000; }
.player .form-check-label { color: #f8fafc; }
.script { max-height: 60vh; overflow-y: auto; position: relative; }
.sec { font-weight: 700; margin: 0.9rem 0.5rem 0.25rem; padding-top: 0.6rem; border-top: 1px solid #e2e8f0; }
.sec:first-child { border-top: 0; margin-top: 0.25rem; }
.ln { display: flex; gap: 0.6rem; padding: 0.4rem 0.5rem; border-radius: 8px; cursor: pointer; align-items: baseline; }
.ln:hover { background: #f1f5f9; }
.ln.cur { background: #fef3c7; }
.ln:not(.host) .txt { font-weight: 600; }
.tag { flex: none; width: 4.6rem; font-size: 0.7rem; font-weight: 700; text-align: center; border-radius: 6px; padding: 0.1rem 0; }
.ep-list { max-height: 50vh; overflow-y: auto; }
.ep { cursor: pointer; }
.min-w-0 { min-width: 0; }
.prompt { white-space: pre-wrap; max-height: 260px; overflow-y: auto; background: #f8fafc; border: 1px solid #e2e8f0; border-radius: 8px; padding: 0.6rem; }
.mono { font-family: ui-monospace, SFMono-Regular, Menlo, monospace; }
.md :deep(table) { width: 100%; font-size: 0.9rem; }
.md :deep(th), .md :deep(td) { border-bottom: 1px solid #e2e8f0; padding: 0.35rem 0.5rem; vertical-align: top; }
</style>
