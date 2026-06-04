/**
 * Shared helpers for catalog / user / collection word rows.
 */

export function normalizeWordRow(row) {
  if (row && typeof row === 'object' && row.word && typeof row.word === 'object') {
    return { ...row.word, ...row }
  }
  return row
}

export function wordNumericId(w) {
  const id = w?.id ?? w?.word_id
  if (id == null) return null
  const n = Number(id)
  return Number.isFinite(n) ? n : null
}

export function collectionNumericId(c) {
  const id = c?.id ?? c?.collection_id
  if (id == null) return null
  const n = Number(id)
  return Number.isFinite(n) ? n : null
}

export function getCollectionName(c) {
  return c?.name || c?.collection_name || ''
}

export function getCollectionDescription(c) {
  return c?.description || c?.about || ''
}

export function getJapanese(w) {
  return w?.japan || w?.kana || w?.character || ''
}

export function getReading(w) {
  return w?.reading || w?.kana || ''
}

export function getEnglish(w) {
  return w?.english || ''
}

export function getRussian(w) {
  return w?.russian || ''
}
