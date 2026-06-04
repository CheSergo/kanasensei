/** @param {string} str e.g. "あ / a" */
export function extractRomaji(str) {
  const match = str.match(/\/\s*([a-z]+)/i)
  return match ? match[1] : null
}

/**
 * One practice "combination" button = 3 yōon (e.g. きゃ・きゅ・きょ → kya, kyu, kyo).
 * Hiragana API often uses per-syllable romaji while UI keys use the -a form only.
 */
export const COMBO_COLUMN_ROMANJI = Object.freeze({
  kya: ['kya', 'kyu', 'kyo'],
  sha: ['sha', 'shu', 'sho'],
  cha: ['cha', 'chu', 'cho'],
  nya: ['nya', 'nyu', 'nyo'],
  hya: ['hya', 'hyu', 'hyo'],
  mya: ['mya', 'myu', 'myo'],
  rya: ['rya', 'ryu', 'ryo'],
  gya: ['gya', 'gyu', 'gyo'],
  ja: ['ja', 'ju', 'jo'],
  dya: ['dya', 'dyu', 'dyo'],
  bya: ['bya', 'byu', 'byo'],
  pya: ['pya', 'pyu', 'pyo']
})

function normalizeRomajiToken(row) {
  return typeof row.romaji === 'string'
    ? row.romaji.trim().toLowerCase()
    : row.romaji != null
      ? String(row.romaji).trim().toLowerCase()
      : ''
}

/** @param {unknown} symbol */
export function kanaSymbolDisplayParts(symbol) {
  if (symbol == null) return []
  if (Array.isArray(symbol)) return symbol.map((x) => String(x))
  const str = String(symbol).replace(/\s+/g, '')
  return str.length > 0 ? [...str] : []
}

/**
 * UI toggles use romaji keys (e.g. kya, nya). Some APIs use a different `family` for yōon rows.
 * @param {object} row
 * @param {Record<string, boolean>} fam
 */
export function rowMatchesKanaPracticeSelection(row, fam) {
  if (!fam || typeof fam !== 'object') return false
  if (row.family != null && row.family !== '' && fam[row.family]) return true
  const rom = normalizeRomajiToken(row)
  if (rom && fam[rom]) return true
  for (const [colKey, variants] of Object.entries(COMBO_COLUMN_ROMANJI)) {
    if (fam[colKey] && rom && variants.includes(rom)) return true
  }
  return false
}

/**
 * Family key to store in practice maps (must match UI toggle keys for Result / train-again).
 * @param {object} row
 * @param {Record<string, boolean>} fam
 */
export function resolvedKanaPracticeFamily(row, fam) {
  if (row.family != null && row.family !== '' && fam[row.family]) return row.family
  const rom = normalizeRomajiToken(row)
  if (rom && fam[rom]) return rom
  for (const [colKey, variants] of Object.entries(COMBO_COLUMN_ROMANJI)) {
    if (fam[colKey] && rom && variants.includes(rom)) return colKey
  }
  return row.family ?? rom
}

/**
 * @param {object} row
 * @param {Record<string, boolean>} reSelectedMap
 */
export function rowMatchesReselectMap(row, reSelectedMap) {
  if (!reSelectedMap || typeof reSelectedMap !== 'object') return false
  if (row.family != null && reSelectedMap[row.family]) return true
  const rom = typeof row.romaji === 'string' ? row.romaji.trim().toLowerCase() : ''
  if (rom && reSelectedMap[rom]) return true
  for (const [colKey, variants] of Object.entries(COMBO_COLUMN_ROMANJI)) {
    if (reSelectedMap[colKey] && rom && variants.includes(rom)) return true
  }
  return false
}
