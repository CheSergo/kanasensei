import { api } from '@/stores/api'

/**
 * @typedef {{
 *   current_page: number,
 *   page_size: number,
 *   first_page: number,
 *   last_page: number,
 *   total_records: number
 * }} CatalogMetadata
 */

/**
 * Expected backend routes (adjust paths here if your Go router differs):
 * - GET    /v1/me/words
 * - POST   /v1/me/words   body: { word_id }
 * - DELETE /v1/me/words/:wordId
 * - POST   /v1/words        create catalog row (admin-only; app shows this only to admins)
 */

/**
 * Normalizes list payloads from GET /v1/me/words (shape may vary by backend).
 * @param {unknown} data
 * @returns {object[]}
 */
export function normalizeUserWordsList(data) {
  if (data == null) return []
  if (Array.isArray(data)) return data
  if (Array.isArray(data.words)) return data.words
  if (Array.isArray(data.items)) return data.items
  if (Array.isArray(data.results)) return data.results
  return []
}

/**
 * Extract numeric word id from POST /v1/words response.
 * @param {object} data
 * @returns {number|null}
 */
export function extractCreatedWordId(data) {
  if (data == null) return null
  const w = data.word ?? data
  const id = w.id ?? w.word_id
  if (id == null) return null
  const n = Number(id)
  return Number.isFinite(n) ? n : null
}

/** @returns {Promise<object[]>} */
export async function fetchUserWords() {
  const res = await api.get('/v1/me/words')
  return normalizeUserWordsList(res)
}

/** @param {number|string} wordId */
export async function addUserWordLink(wordId) {
  await api.post('/v1/me/words', { word_id: Number(wordId) })
}

/** @param {number|string} wordId */
export async function removeUserWordLink(wordId) {
  await api.delete(`/v1/me/words/${encodeURIComponent(String(wordId))}`)
}

/**
 * Create a row in global `words` (requires backend POST /v1/words).
 * @param {{ japan: string, reading: string, kana: string, english?: string, russian?: string, part_of_speech?: string, level?: string, tags?: string[] }} payload
 */
export async function createCatalogWord(payload) {
  return api.post('/v1/words', payload)
}

/** @type {ReadonlySet<string>} */
const CATALOG_SORT_FIELDS = new Set(['japan', 'kana', 'russian', 'english'])

/**
 * Build API `sort` query value: field or `-field` for descending.
 * @param {string} [sort]
 */
export function normalizeCatalogSortParam(sort) {
  const raw = sort != null ? String(sort).trim() : ''
  if (!raw) return 'japan'
  const desc = raw.startsWith('-')
  const base = desc ? raw.slice(1) : raw
  if (!CATALOG_SORT_FIELDS.has(base)) return 'japan'
  return desc ? `-${base}` : base
}

/**
 * Normalize GET /v1/words (global catalog) list payloads.
 * @param {unknown} data
 * @returns {object[]}
 */
export function normalizeCatalogList(data) {
  if (data == null) return []
  if (Array.isArray(data)) return data
  if (Array.isArray(data.words)) return data.words
  if (Array.isArray(data.items)) return data.items
  if (Array.isArray(data.results)) return data.results
  return []
}

/**
 * @param {unknown} raw
 * @returns {CatalogMetadata | null}
 */
export function normalizeCatalogMetadata(raw) {
  if (raw == null || typeof raw !== 'object') return null
  const m = /** @type {Record<string, unknown>} */ (raw)
  const num = (k) => {
    const v = m[k]
    const n = typeof v === 'number' ? v : Number(v)
    return Number.isFinite(n) ? n : null
  }
  const current = num('current_page') ?? 1
  const pageSize = num('page_size') ?? 25
  const first = num('first_page') ?? 1
  const last = num('last_page') ?? 1
  const total = num('total_records')
  return {
    current_page: Math.max(1, current),
    page_size: Math.max(1, pageSize),
    first_page: Math.max(1, first),
    last_page: Math.max(1, last),
    total_records: total != null && Number.isFinite(total) ? Math.max(0, total) : 0
  }
}

/**
 * Authenticated fetch of global words table (for Dictionary picker).
 * @param {{ page?: number, page_size?: number, search?: string, sort?: string }} [opts]
 * @returns {Promise<{ words: object[], metadata: CatalogMetadata | null }>}
 */
export async function fetchGlobalWordsCatalog(opts = {}) {
  const page = opts.page ?? 1
  const pageSize = opts.page_size ?? 25
  const sort = normalizeCatalogSortParam(opts.sort)
  const params = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
    sort
  })
  const q = opts.search != null ? String(opts.search).trim() : ''
  if (q) params.set('search', q)
  const res = await api.get(`/v1/words?${params.toString()}`)
  const metadataRaw = res?.metadata ?? res?.metadat ?? null
  const metadata = normalizeCatalogMetadata(metadataRaw)
  const words = normalizeCatalogList(res)
  return { words, metadata }
}
