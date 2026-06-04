#!/usr/bin/env python3
"""Emit db/migrations/000014_more_words.{up,down}.sql — exactly 400 new rows (≠ 000012)."""

from __future__ import annotations

import pathlib

ROOT = pathlib.Path(__file__).resolve().parents[1]
UP_SQL = ROOT / "db" / "migrations" / "000014_more_words.up.sql"
DOWN_SQL = ROOT / "db" / "migrations" / "000014_more_words.down.sql"

MARK = "migration_014"

M12 = {
    "ありがとう",
    "おはよう",
    "こんにちは",
    "こんばんは",
    "さようなら",
    "はい",
    "いいえ",
    "お願いします",
    "すみません",
    "ごめんなさい",
    "私",
    "あなた",
    "彼",
    "彼女",
    "これ",
    "それ",
    "あれ",
    "ここ",
    "そこ",
    "あそこ",
    "時間",
    "今日",
    "明日",
    "昨日",
    "曜日",
    "月",
    "年",
    "学校",
    "先生",
    "学生",
    "友達",
    "家",
    "人",
    "名前",
    "電話",
    "番号",
    "店",
    "食べる",
    "飲む",
    "行く",
    "来る",
    "見る",
    "聞く",
    "話す",
    "読む",
    "書く",
    "買う",
    "高い",
    "安い",
    "新しい",
    "古い",
    "大きい",
    "小さい",
    "良い",
    "悪い",
    "暑い",
    "寒い",
    "好き",
    "嫌い",
    "上",
    "下",
    "左",
    "右",
    "近い",
    "遠い",
    "歩く",
    "走る",
    "休む",
    "働く",
    "起きる",
    "寝る",
    "遊ぶ",
    "買い物",
    "料理",
    "水",
    "お茶",
    "ご飯",
    "肉",
    "魚",
    "野菜",
    "果物",
    "病院",
    "薬",
    "痛い",
    "熱",
    "天気",
    "雨",
    "雪",
    "花",
    "海",
    "山",
    "映画",
    "音楽",
    "歌",
    "休憩",
}


def esc(s: str) -> str:
    return s.replace("'", "''")


def sql_row(j: str, r: str, k: str, ru: str, en: str, pos: str, tags: tuple[str, ...]) -> str:
    all_tags = (MARK,) + tags
    tg = "', '".join(esc(t) for t in all_tags)
    return (
        f"('{esc(j)}', '{esc(r)}', '{esc(k)}', "
        f"'{esc(ru)}', '{esc(en)}', '{pos}', 'beginner', ARRAY['{tg}'])"
    )


Row = tuple[str, str, str, str, str, str, tuple[str, ...]]


def build_rows() -> list[Row]:
    rows: list[Row] = []
    seen: set[str] = set(M12)

    def add(japan: str, reading: str, kana: str, russian: str, english: str, pos: str, tags: tuple[str, ...]):
        if japan in seen:
            raise RuntimeError(f"duplicate japan literal: {japan!r}")
        seen.add(japan)
        rows.append((japan, reading, kana, russian, english, pos, tags))

    # Expressions & fillers
    for t in (
        ("いただきます", "itadakimasu", "いただきます", "приятного аппетита (перед едой)", "before eating", "expression", ("everyday", "culture")),
        ("ごちそうさま", "gochisousama", "ごちそうさまでした", "спасибо за еду (после)", "thanks for the meal", "expression", ("everyday", "culture")),
        ("はじめまして", "hajimemashite", "はじめまして", "приятно познакомиться", "nice to meet you", "expression", ("greeting",)),
        ("どういたしまして", "douitashimashite", "どういたしまして", "пожалуйста (ответ на спасибо)", "you are welcome", "expression", ("polite",)),
        ("おかげさまで", "okagesamade", "おかげさまで", "спасибо; всё хорошо", "thanks I'm fine", "expression", ("polite",)),
        ("よろしくおねがいします", "yoroshikuonegaishimasu", "よろしくおねがいします", "прошу хорошо ко мне", "please treat me well", "expression", ("polite", "greeting")),
        ("しつれいします", "shitsureeshimasu", "しつれいします", "прощаюсь входя/выходя", "excuse me", "expression", ("polite",)),
        ("かしこまりました", "kashikomarimashita", "かしこまりました", "слушаюсь", "yes Sir/Ma'am", "expression", ("polite",)),
        ("おねがい", "onegai", "おねがい", "пожалуйста (кор.)", "please (short)", "interjection", ("polite",)),
        ("どうも", "doumo", "どうも", "спасибо (кратко)", "thanks (casual)", "interjection", ("greeting",)),
        ("どうぞ", "douzo", "どうぞ", "угощайся; прошу", "here you go", "interjection", ("polite",)),
        ("たいへん", "taihen", "たいへん", "трудно; какой ужас", "tough / awful", "na-adjective", ("basic",)),
        ("だめ", "dame", "だめ", "плохо; нельзя", "must not / no good", "na-adjective", ("basic",)),
        ("なるほど", "naruhodo", "なるほど", "понятно", "I see", "expression", ("everyday",)),
        ("そうですか", "soudesuka", "そうですか", "так ли? правда?", "really? / I see", "expression", ("everyday",)),
    ):
        add(*t)

    for t in (
        ("まだ", "mada", "まだ", "ещё; пока", "yet / still", "adverb", ("basic",)),
        ("もう", "mou", "もう", "уже", "already", "adverb", ("basic",)),
        ("ときどき", "tokidoki", "ときどき", "иногда", "sometimes", "adverb", ("basic",)),
        ("いつも", "itsumo", "いつも", "всегда", "always", "adverb", ("basic",)),
        ("たぶん", "tabun", "たぶん", "вероятно", "perhaps", "adverb", ("basic",)),
        ("とても", "totemo", "とても", "очень", "very", "adverb", ("basic",)),
        ("すこし", "sukoshi", "すこし", "немного", "a little", "adverb", ("basic",)),
        ("ちょっと", "chotto", "ちょっと", "чуть-чуть", "a bit", "adverb", ("basic",)),
        ("たくさん", "takusan", "たくさん", "много", "lots", "adverb", ("basic",)),
        ("ゆっくり", "yukkuri", "ゆっくり", "медленно", "slowly", "adverb", ("basic",)),
        ("はやく", "hayaku", "はやく", "быстро", "quickly", "adverb", ("basic",)),
        ("はじめて", "hajimete", "はじめて", "впервые", "first time", "adverb", ("basic",)),
        ("いま", "ima", "いま", "сейчас", "now", "noun", ("time",)),
        ("いつか", "itsuka", "いつか", "когда-нибудь", "someday", "adverb", ("time",)),
        ("いっしょに", "isshoni", "いっしょに", "вместе", "together", "adverb", ("basic",)),
        ("ゆうべ", "yuube", "ゆうべ", "прошлый вечер", "last evening", "noun", ("time",)),
        ("けさ", "kesa", "けさ", "сегодня утром", "this morning", "noun", ("time",)),
        ("だけ", "dake", "だけ", "только", "only", "particle", ("particle",)),
        ("でも", "demo", "でも", "но", "but", "particle", ("particle",)),
        ("そして", "soshite", "そして", "и затем", "and then", "particle", ("particle",)),
        ("だけど", "dakedo", "だけど", "но (раз.)", "but (colloq.)", "particle", ("particle",)),
    ):
        add(*t)

    # Weekdays / months calendar
    weekdays: list[Row] = [
        ("月曜日", "getsuyoubi", "げつようび", "понедельник", "Monday", "noun", ("time", "calendar")),
        ("火曜日", "kayoubi", "かようび", "вторник", "Tuesday", "noun", ("time", "calendar")),
        ("水曜日", "suiyoubi", "すいようび", "среда", "Wednesday", "noun", ("time", "calendar")),
        ("木曜日", "mokuyoubi", "もくようび", "четверг", "Thursday", "noun", ("time", "calendar")),
        ("金曜日", "kinyoubi", "きんようび", "пятница", "Friday", "noun", ("time", "calendar")),
        ("土曜日", "doyoubi", "どようび", "суббота", "Saturday", "noun", ("time", "calendar")),
        ("日曜日", "nichiyoubi", "にちようび", "воскресенье", "Sunday", "noun", ("time", "calendar")),
    ]
    months = [
        ("一月", "ichigatsu", "いちがつ", "январь", "January", "noun", ("time", "calendar")),
        ("二月", "nigatsu", "にがつ", "февраль", "February", "noun", ("time", "calendar")),
        ("三月", "sangatsu", "さんがつ", "март", "March", "noun", ("time", "calendar")),
        ("四月", "shigatsu", "しがつ", "апрель", "April", "noun", ("time", "calendar")),
        ("五月", "gogatsu", "ごがつ", "май", "May", "noun", ("time", "calendar")),
        ("六月", "rokugatsu", "ろくがつ", "июнь", "June", "noun", ("time", "calendar")),
        ("七月", "shichigatsu", "しちがつ", "июль", "July", "noun", ("time", "calendar")),
        ("八月", "hachigatsu", "はちがつ", "август", "August", "noun", ("time", "calendar")),
        ("九月", "kugatsu", "くがつ", "сентябрь", "September", "noun", ("time", "calendar")),
        ("十月", "juugatsu", "じゅうがつ", "октябрь", "October", "noun", ("time", "calendar")),
        ("十一月", "juuichigatsu", "じゅういちがつ", "ноябрь", "November", "noun", ("time", "calendar")),
        ("十二月", "juunigatsu", "じゅうにがつ", "декабрь", "December", "noun", ("time", "calendar")),
    ]
    for t in weekdays + months:
        add(*t)

    # Hiragana number words (things)
    nwords = (
        ("ひとつ", "hitotsu", "ひとつ", "одна штука", "one thing", "noun", ("number", "counter")),
        ("ふたつ", "futatsu", "ふたつ", "две штуки", "two things", "noun", ("number", "counter")),
        ("みっつ", "mittsu", "みっつ", "три штуки", "three things", "noun", ("number", "counter")),
        ("よっつ", "yottsu", "よっつ", "четыре штуки", "four things", "noun", ("number", "counter")),
        ("いつつ", "itsutsu", "いつつ", "пять штук", "five things", "noun", ("number", "counter")),
        ("むっつ", "muttsu", "むっつ", "шесть штук", "six things", "noun", ("number", "counter")),
        ("ななつ", "nanatsu", "ななつ", "семь штук", "seven things", "noun", ("number", "counter")),
        ("やっつ", "yattsu", "やっつ", "восемь штук", "eight things", "noun", ("number", "counter")),
        ("ここのつ", "kokonotsu", "ここのつ", "девять штук", "nine things", "noun", ("number", "counter")),
        ("とお", "too", "とお", "десять штук", "ten things", "noun", ("number", "counter")),
        ("ひゃく", "hyaku", "ひゃく", "сто", "hundred (number)", "noun", ("number",)),
        ("せん", "sen", "せん", "тысяча", "thousand", "noun", ("number",)),
    )
    for t in nwords:
        add(*t)

    # Core kanji numbers (digits)
    kanji_nums = (
        ("一", "ichi", "いち", "один", "one (symbol)", "noun", ("number",)),
        ("二", "ni", "に", "два", "two (symbol)", "noun", ("number",)),
        ("三", "san", "さん", "три", "three (symbol)", "noun", ("number",)),
        ("四", "yon", "よん", "четыре", "four", "noun", ("number",)),
        ("五", "go", "ご", "пять", "five", "noun", ("number",)),
        ("六", "roku", "ろく", "шесть", "six", "noun", ("number",)),
        ("七", "nana", "なな", "семь", "seven", "noun", ("number",)),
        ("八", "hachi", "はち", "восемь", "eight", "noun", ("number",)),
        ("九", "kyuu", "きゅう", "девять", "nine", "noun", ("number",)),
        ("十", "juu", "じゅう", "десять", "ten", "noun", ("number",)),
    )
    for t in kanji_nums:
        add(*t)

    # Family
    family = (
        ("おかあさん", "okaasan", "おかあさん", "мама", "mom", "noun", ("people",)),
        ("おとうさん", "otousan", "おとうさん", "папа", "dad", "noun", ("people",)),
        ("おねえさん", "oneesan", "おねえさん", "старшая сестра / девушка", "older sister / young lady", "noun", ("people",)),
        ("おにいさん", "oniisan", "おにいさん", "старший брат / юноша", "older brother / young man", "noun", ("people",)),
        ("おとうと", "otouto", "おとうと", "младший брат", "younger brother", "noun", ("people",)),
        ("いもうと", "imouto", "いもうと", "младшая сестра", "younger sister", "noun", ("people",)),
        ("りょうしん", "ryoushin", "りょうしん", "родители", "parents", "noun", ("people",)),
        ("おじいさん", "ojiisan", "おじいさん", "дедушка", "grandfather", "noun", ("people",)),
        ("おばあさん", "obaasan", "おばあさん", "бабушка", "grandmother", "noun", ("people",)),
        ("むすこ", "musuko", "むすこ", "сын", "son", "noun", ("people",)),
        ("むすめ", "musume", "むすめ", "дочь", "daughter", "noun", ("people",)),
        ("べびい", "bebii", "べびい", "малыш", "baby", "noun", ("people", "katakana")),
    )
    for t in family:
        add(*t)

    # Body
    body = (
        ("目", "me", "め", "глаз", "eye", "noun", ("body",)),
        ("耳", "mimi", "みみ", "ухо", "ear", "noun", ("body",)),
        ("口", "kuchi", "くち", "рот", "mouth", "noun", ("body",)),
        ("は", "ha", "は", "зубы", "teeth/tooth", "noun", ("body",)),
        ("頭", "atama", "あたま", "голова", "head", "noun", ("body",)),
        ("手", "te", "て", "рука", "hand", "noun", ("body",)),
        ("足", "ashi", "あし", "нога / ступня", "leg / foot", "noun", ("body",)),
        ("指", "yubi", "ゆび", "палец", "finger", "noun", ("body",)),
        ("首", "kubi", "くび", "шея", "neck", "noun", ("body",)),
        ("腕", "ude", "うで", "предплечье", "arm", "noun", ("body",)),
        ("背中", "senaka", "せなか", "спина", "back", "noun", ("body",)),
        ("おなか", "onaka", "おなか", "живот", "belly", "noun", ("body",)),
        ("心", "kokoro", "こころ", "сердце; дух", "heart; mind", "noun", ("body",)),
        ("気持ち", "kimochi", "きもち", "ощущение; настроение", "feeling", "noun", ("basic",)),
    )
    for t in body:
        add(*t)

    # Animals / nature (simple)
    for t in (
        ("犬", "inu", "いぬ", "собака", "dog", "noun", ("animal",)),
        ("ねこ", "neko", "ねこ", "кошка", "cat", "noun", ("animal",)),
        ("鳥", "tori", "とり", "птица", "bird", "noun", ("animal",)),
        ("馬", "uma", "うま", "лошадь", "horse", "noun", ("animal",)),
        ("牛", "ushi", "うし", "корова", "cow", "noun", ("animal",)),
        ("豚", "buta", "ぶた", "свинья", "pig", "noun", ("animal",)),
        ("ひつじ", "hitsuji", "ひつじ", "овца", "sheep", "noun", ("animal",)),
        ("象", "zou", "ぞう", "слон", "elephant", "noun", ("animal",)),
        ("ねずみ", "nezumi", "ねずみ", "мышь", "mouse", "noun", ("animal",)),
        ("ヘビ", "hebi", "へび", "змея", "snake", "noun", ("animal", "katakana")),
        ("ライオン", "raion", "らいおん", "лев", "lion", "noun", ("animal", "katakana")),
        ("鹿", "shika", "しか", "олень", "deer", "noun", ("animal",)),
        ("木", "ki", "き", "дерево", "tree", "noun", ("nature",)),
        ("川", "kawa", "かわ", "река", "river", "noun", ("nature",)),
        ("星", "hoshi", "ほし", "звезда", "star", "noun", ("nature",)),
        ("風", "kaze", "かぜ", "ветер", "wind", "noun", ("nature",)),
        ("雲", "kumo", "くも", "облако", "cloud", "noun", ("nature",)),
        ("空", "sora", "そら", "небо", "sky", "noun", ("nature",)),
        ("太陽", "taiyou", "たいよう", "солнце", "sun", "noun", ("nature",)),
        ("池", "ike", "いけ", "пруд", "pond", "noun", ("nature",)),
    ):
        add(*t)

    vocab_path = pathlib.Path(__file__).with_name("m014_vocab.txt")
    text = vocab_path.read_text(encoding="utf-8")
    for raw in text.splitlines():
        line = raw.strip()
        if not line:
            continue
        parts = line.split("|")
        if len(parts) != 7:
            raise RuntimeError(f"m014_vocab.txt: expected 7 fields, got {len(parts)}: {line!r}")
        j, rd, kk, ru, en, pos, tags_s = [p.strip() for p in parts]
        tags = tuple(t.strip() for t in tags_s.split(",") if t.strip())
        add(j, rd, kk, ru, en, pos, tags)

    return rows


def write_sql() -> None:
    rows = build_rows()
    if len(rows) != 400:
        raise RuntimeError(f"expected 400 rows, got {len(rows)}")

    UP_SQL.parent.mkdir(parents=True, exist_ok=True)
    lines = ["BEGIN;", "INSERT INTO words (japan, reading, kana, russian, english, part_of_speach, level, tags) VALUES"]
    lines.append(",\n".join(sql_row(*r) for r in rows) + ";")
    lines.append("COMMIT;")
    UP_SQL.write_text("\n".join(lines) + "\n", encoding="utf-8")

    DOWN_SQL.write_text(
        "BEGIN;\nDELETE FROM words WHERE 'migration_014' = ANY(tags);\nCOMMIT;\n",
        encoding="utf-8",
    )


if __name__ == "__main__":
    write_sql()