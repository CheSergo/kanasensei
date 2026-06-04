import { getHiraganaList, getKatakanaList } from '@/utils/getList'

/** @typedef {'hiragana'|'katakana'} KanaPracticeScript */

const familiesDakutenHira = ['が / ga', 'ざ / za', 'だ / da', 'ば / ba', 'ぱ / pa']
const familiesDakutenKata = ['ガ / ga', 'ザ / za', 'ダ / da', 'バ / ba', 'パ / pa']

const familiesComboHira = [
  'きゃ / kya',
  'しゃ / sha',
  'ちゃ / cha',
  'にゃ / nya',
  'ひゃ / hya',
  'みゃ / mya',
  'りゃ / rya',
  'ぎゃ / gya',
  'じゃ / ja',
  'ぢゃ / dya',
  'びゃ / bya',
  'ぴゃ / pya'
]
const familiesComboKata = [
  'キャ / kya',
  'シャ / sha',
  'チャ / cha',
  'ニャ / nya',
  'ヒャ / hya',
  'ミャ / mya',
  'リャ / rya',
  'ギャ / gya',
  'ジャ / ja',
  'ヂャ / dya',
  'ビャ / bya',
  'ピャ / pya'
]

const MAIN_FAMILY_DEFAULT = {
  a: false,
  ka: false,
  sa: false,
  ta: false,
  na: false,
  ha: false,
  ma: false,
  ya: false,
  ra: false,
  wa: false
}

export const practiceKanaScripts = {
  hiragana: {
    fetchList: getHiraganaList,
    /** @param {unknown} payload */
    getRows(payload) {
      return payload && typeof payload === 'object' && 'hiragana' in payload ? payload.hiragana : null
    },
    columnMainTitleKey: 'practiceKana.columnHiragana',
    ariaMainToggleKey: 'practiceKana.ariaToggleMainHira',
    familiesMain: ['あ / a', 'か / ka', 'さ / sa', 'た / ta', 'な / na', 'は / ha', 'ま / ma', 'や / ya', 'ら / ra', 'わ / wa'],
    familiesDakuten: familiesDakutenHira,
    familiesCombination: familiesComboHira,
    cloneMainSelections: () => ({ ...MAIN_FAMILY_DEFAULT })
  },
  katakana: {
    fetchList: getKatakanaList,
    /** @param {unknown} payload */
    getRows(payload) {
      return payload && typeof payload === 'object' && 'katakana' in payload ? payload.katakana : null
    },
    columnMainTitleKey: 'practiceKana.columnKatakana',
    ariaMainToggleKey: 'practiceKana.ariaToggleMainKata',
    familiesMain: ['ア / a', 'カ / ka', 'サ / sa', 'タ / ta', 'ナ / na', 'ハ / ha', 'マ / ma', 'ヤ / ya', 'ラ / ra', 'ワ / wa'],
    familiesDakuten: familiesDakutenKata,
    familiesCombination: familiesComboKata,
    cloneMainSelections: () => ({ ...MAIN_FAMILY_DEFAULT })
  }
}
