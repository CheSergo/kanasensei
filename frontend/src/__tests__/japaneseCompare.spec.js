import { describe, expect, it } from 'vitest'
import { answersMatch } from '@/utils/japaneseCompare'

describe('answersMatch', () => {
  it('matches identical kana', () => {
    expect(answersMatch('あそこ', 'あそこ')).toBe(true)
  })

  it('accepts katakana input when expected is hiragana (kana mode)', () => {
    expect(answersMatch('アニメ', 'あにめ', { scriptAgnostic: true })).toBe(true)
  })

  it('does not treat different words as equal', () => {
    expect(answersMatch('アニメ', 'あそこ', { scriptAgnostic: true })).toBe(false)
  })
})
