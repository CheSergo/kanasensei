/**
 * Normalize user-typed Japanese for comparison (Unicode NFKC + trim).
 * @param {string} [s]
 * @returns {string}
 */
export function normalizeJapaneseInput(s) {
  if (s == null || typeof s !== 'string') return ''
  return s.normalize('NFKC').trim()
}

const HIRAGANA_START = 0x3041
const HIRAGANA_END = 0x3096
const KATAKANA_START = 0x30a1
const KATAKANA_END = 0x30f6
const KANA_SCRIPT_OFFSET = 0x60

/**
 * Convert katakana syllables to hiragana; other characters unchanged.
 * @param {string} [s]
 * @returns {string}
 */
export function toHiragana(s) {
  if (s == null || typeof s !== 'string') return ''
  let out = ''
  for (const ch of s) {
    const cp = ch.codePointAt(0)
    if (cp >= KATAKANA_START && cp <= KATAKANA_END) {
      out += String.fromCodePoint(cp - KANA_SCRIPT_OFFSET)
    } else {
      out += ch
    }
  }
  return out
}

/**
 * Convert hiragana syllables to katakana; other characters unchanged.
 * @param {string} [s]
 * @returns {string}
 */
export function toKatakana(s) {
  if (s == null || typeof s !== 'string') return ''
  let out = ''
  for (const ch of s) {
    const cp = ch.codePointAt(0)
    if (cp >= HIRAGANA_START && cp <= HIRAGANA_END) {
      out += String.fromCodePoint(cp + KANA_SCRIPT_OFFSET)
    } else {
      out += ch
    }
  }
  return out
}

/**
 * @param {string} userInput
 * @param {string} expected
 * @param {{ scriptAgnostic?: boolean }} [options] When true, hiragana and katakana spellings match.
 * @returns {boolean}
 */
export function answersMatch(userInput, expected, options = {}) {
  const user = normalizeJapaneseInput(userInput)
  const exp = normalizeJapaneseInput(expected)
  if (user === exp) return true
  if (!options.scriptAgnostic) return false
  return toHiragana(user) === toHiragana(exp)
}
