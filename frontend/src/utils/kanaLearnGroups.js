/**
 * Split ordered kana rows (from API with order_num) into study sections.
 * Assumes curriculum order: gojūon (46), then dakuten/handakuten (~25), then yōon combos (rest).
 */
export function splitKanaForLearn(items) {
  const sorted = [...(items || [])].sort((a, b) => (a.order_num ?? 0) - (b.order_num ?? 0))
  const n = sorted.length
  if (n === 0) {
    return { basic: [], dakuten: [], combination: [] }
  }
  if (n <= 46) {
    return { basic: sorted, dakuten: [], combination: [] }
  }
  const basic = sorted.slice(0, 46)
  const dakuten = sorted.slice(46, 71)
  const combination = sorted.slice(71)
  return { basic, dakuten, combination }
}

/**
 * Build the classic 5-column gojūon chart: 7 full rows, ya-row with gaps,
 * ra-row full, wa-row (わ · · · を), then ん row.
 * Expects curriculum order (46 basic kana). Returns null if fewer than 46 items.
 * @param {object[]} items
 * @returns {(object | null)[][] | null} rows of length 5 (null = empty cell)
 */
export function layoutBasicKanaChartRows(items) {
  const sorted = [...(items || [])].sort((a, b) => (a.order_num ?? 0) - (b.order_num ?? 0))
  if (sorted.length < 46) return null
  const list = sorted.slice(0, 46)
  let i = 0
  /** @type {(object | null)[][]} */
  const rows = []
  for (let r = 0; r < 7; r++) {
    rows.push(list.slice(i, i + 5))
    i += 5
  }
  rows.push([list[i], null, list[i + 1], null, list[i + 2]])
  i += 3
  rows.push(list.slice(i, i + 5))
  i += 5
  rows.push([list[i], null, null, null, list[i + 1]])
  i += 2
  rows.push([list[i], null, null, null, null])
  return rows
}
