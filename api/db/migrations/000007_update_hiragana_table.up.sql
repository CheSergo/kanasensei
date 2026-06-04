UPDATE hiragana 
SET family = CASE 
    WHEN hiragana_id BETWEEN 1 AND 5 THEN 'a'
    WHEN hiragana_id BETWEEN 6 AND 10 THEN 'ka'
    WHEN hiragana_id BETWEEN 11 AND 15 THEN 'sa'
    WHEN hiragana_id BETWEEN 16 AND 20 THEN 'ta'
    WHEN hiragana_id BETWEEN 21 AND 25 THEN 'na'
    WHEN hiragana_id BETWEEN 26 AND 30 THEN 'ha'
    WHEN hiragana_id BETWEEN 31 AND 35 THEN 'ma'
    WHEN hiragana_id BETWEEN 36 AND 38 THEN 'ya'
    WHEN hiragana_id BETWEEN 39 AND 43 THEN 'ra'
    WHEN hiragana_id BETWEEN 44 AND 46 THEN 'wa'
    WHEN hiragana_id BETWEEN 47 AND 51 THEN 'ga'
    WHEN hiragana_id BETWEEN 52 AND 56 THEN 'za'
    WHEN hiragana_id BETWEEN 57 AND 61 THEN 'da'
    WHEN hiragana_id BETWEEN 62 AND 66 THEN 'ba'
    WHEN hiragana_id BETWEEN 67 AND 71 THEN 'pa'
END
WHERE hiragana_id BETWEEN 1 AND 71;
