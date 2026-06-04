import { config } from '@/config'

const apiUrl = config.apiUrl

function normalizeWordsResponse(data) {
  if (data == null) return []
  if (Array.isArray(data)) return data
  if (Array.isArray(data.results)) return data.results
  if (Array.isArray(data.words)) return data.words
  if (Array.isArray(data.items)) return data.items
  return []
}

function buildApiUrl(path, params) {
  const search = new URLSearchParams()
  Object.entries(params).forEach(([key, value]) => {
    if (value !== undefined && value !== null && value !== '') {
      search.set(key, String(value))
    }
  })
  const qs = search.toString()
  return `${apiUrl}${path}${qs ? `?${qs}` : ''}`
}

async function fetchJson(url) {
  const response = await fetch(url, {
    method: 'GET',
    headers: { 'Content-Type': 'application/json' },
  })
  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`)
  }
  return response.json()
}

/**
 * GET /v1/words — pass any query keys your API supports (e.g. kana, reading, japan, level).
 * @param {Record<string, string|number|boolean>} [params]
 * @returns {Promise<object[]|null>}
 */
export async function getWordsList(params = {}) {
  try {
    const data = await fetchJson(buildApiUrl('/v1/words', params))
    return normalizeWordsResponse(data)
  } catch {
    return null
  }
}

export async function getHiraganaList({ romaji, page, page_size, sort } = {}) {
  try {
    return await fetchJson(
      buildApiUrl('/v1/hiragana', { romaji, page, page_size, sort })
    )
  } catch {
    return null
  }
}

export async function getKatakanaList({ romaji, page, page_size, sort } = {}) {
  try {
    return await fetchJson(
      buildApiUrl('/v1/katakana', { romaji, page, page_size, sort })
    )
  } catch {
    return null
  }
}
