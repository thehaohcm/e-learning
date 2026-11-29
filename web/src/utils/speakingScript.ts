// Parser for "Daily Speaking" podcast scripts (see api/internal/ai/speaking.go
// for the format the AI is asked to write). Pasted scripts from other AIs are
// accepted too, so the parser is forgiving about Markdown decoration:
//
//   **HOST:** Vietnamese text with *English words* in asterisks
//   - A: English line            B [slow]: English line, read slowly
//   ### Tình huống 1: ...        (section heading)
//   ## Phần 2 / Phần 3 ...       (vocabulary table / key sentences: not read)

export type Speaker = 'HOST' | 'A' | 'B'
export type Lang = 'vi' | 'en'

export interface Part { lang: Lang; text: string }
export interface Line { kind: 'line'; who: Speaker; slow: boolean; parts: Part[] }
export interface Section { kind: 'section'; title: string }
export type Item = Line | Section

export interface ParsedScript {
  title: string
  items: Item[]
  /** indexes into items of the readable lines, in order */
  lines: number[]
  vocabMd: string
  keySentences: string[]
}

const VI_CHARS = /[àáảãạăằắẳẵặâầấẩẫậèéẻẽẹêềếểễệìíỉĩịòóỏõọôồốổỗộơờớởỡợùúủũụưừứửữựỳýỷỹỵđ]/i
const SPEAKER = /^(?:[-•>]\s*)?\**\s*(HOST|A|B)\s*(\[\s*slow\s*\])?\s*\**\s*[:：]\s*\**\s*(.*)$/i
const PART = /^#{0,6}\s*\**\s*Ph[ầa]n\s*([123])\b/i

function cleanText(s: string): string {
  return s.replace(/\*\*/g, '').replace(/__/g, '').replace(/\s+/g, ' ').trim()
}

/** HOST text → Vietnamese with English parts marked by *x*, "x" or “x”. */
function splitHost(t: string): Part[] {
  const out: Part[] = []
  const re = /\*([^*]+)\*|"([^"]+)"|“([^”]+)”/g
  let last = 0
  let m: RegExpExecArray | null
  const push = (lang: Lang, text: string) => {
    if (!text.trim()) return
    const prev = out[out.length - 1]
    if (prev && prev.lang === lang) prev.text += text
    else out.push({ lang, text })
  }
  while ((m = re.exec(t))) {
    const inner = m[1] ?? m[2] ?? m[3] ?? ''
    if (m.index > last) push('vi', t.slice(last, m.index))
    const english = !VI_CHARS.test(inner) && /[a-z]/i.test(inner)
    // quoted Vietnamese keeps its quotes so it still reads as a quote
    push(english ? 'en' : 'vi', english ? inner : m[0].replace(/\*/g, ''))
    last = re.lastIndex
  }
  if (last < t.length) push('vi', t.slice(last))
  return out.map((p) => ({ lang: p.lang, text: p.text.replace(/\s+/g, ' ').trim() })).filter((p) => p.text)
}

export function parseScript(src: string): ParsedScript {
  const items: Item[] = []
  const lines: number[] = []
  let title = ''
  let part = 1
  const vocab: string[] = []
  const keys: string[] = []

  for (const raw of src.split(/\r?\n/)) {
    const s = raw.trim()
    if (!s) continue
    const p = s.match(PART)
    if (p) { part = Number(p[1]); continue }
    if (part === 2) { vocab.push(raw); continue }
    if (part === 3) {
      const k = s.match(/^\d+\s*[.)]\s*(.+)$/)
      if (k) keys.push(cleanText(k[1]).replace(/\*/g, ''))
      continue
    }
    if (!title) {
      const t = s.replace(/^[#*_\s]+|[*_\s]+$/g, '')
      if (/^T[ậa]p\s*\d+/i.test(t)) { title = t; continue }
    }
    const h = s.match(/^#{1,6}\s*(.+)$/)
    if (h) { items.push({ kind: 'section', title: cleanText(h[1]).replace(/\*/g, '') }); continue }
    const m = s.match(SPEAKER)
    if (!m) continue
    const who = m[1].toUpperCase() as Speaker
    const body = cleanText(m[3])
    if (!body) continue
    const parts: Part[] = who === 'HOST' ? splitHost(body) : [{ lang: 'en', text: body.replace(/\*/g, '') }]
    if (!parts.length) continue
    lines.push(items.length)
    items.push({ kind: 'line', who, slow: !!m[2], parts })
  }
  return { title, items, lines, vocabMd: vocab.join('\n').trim(), keySentences: keys }
}

/** Split text into pieces short enough for the TTS service (≤ max chars), on sentence ends. */
export function chunkText(text: string, max = 260): string[] {
  const sentences = text.match(/[^.!?…]+[.!?…]*["”')\]]*\s*/g) ?? [text]
  const out: string[] = []
  let cur = ''
  for (const s0 of sentences) {
    const s = s0.trim()
    if (!s) continue
    if ((cur + ' ' + s).trim().length <= max) { cur = (cur + ' ' + s).trim(); continue }
    if (cur) out.push(cur)
    if (s.length <= max) { cur = s; continue }
    // a very long sentence: cut on commas, then on spaces
    let rest = s
    while (rest.length > max) {
      let cut = rest.lastIndexOf(', ', max)
      if (cut < max / 3) cut = rest.lastIndexOf(' ', max)
      if (cut <= 0) cut = max
      out.push(rest.slice(0, cut + 1).trim())
      rest = rest.slice(cut + 1).trim()
    }
    cur = rest
  }
  if (cur) out.push(cur)
  return out
}
