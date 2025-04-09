package metaphone

import "strings"

// https://habr.com/ru/post/114947/
// transcription https://www.study.ru/article/fonetika-angliyskogo/transkripciya-i-pravila-chteniya
// https://iloveenglish.ru/stories/view/vse-o-transkriptsii-v-anglijskom-yazike
// https://www.translate.ru/Gramm/Rules/
// https://sloovo.com/ru/biblioteka.php?type=obuchenie&language=EN&category=spravochnik&url=angliyskaya-transkripciya-i-pravila-chteniya
// https://ru.wikipedia.org/wiki/%D0%90%D0%BD%D0%B3%D0%BB%D0%BE-%D1%80%D1%83%D1%81%D1%81%D0%BA%D0%B0%D1%8F_%D0%BF%D1%80%D0%B0%D0%BA%D1%82%D0%B8%D1%87%D0%B5%D1%81%D0%BA%D0%B0%D1%8F_%D1%82%D1%80%D0%B0%D0%BD%D1%81%D0%BA%D1%80%D0%B8%D0%BF%D1%86%D0%B8%D1%8F

type Dict map[rune]bool

func (dict Dict) IsValid(runes []rune) bool {
	for _, r := range runes {
		if _, ok := dict[r]; !ok {
			if !strings.Contains(AlphabetSpace, string(r)) {
				return false
			}
		}
	}
	return true
}

func newDict(alphabet string) Dict {
	m := make(map[rune]bool)
	for _, r := range []rune(alphabet) {
		m[r] = true
	}
	return m
}

const (
	AlphabetNum       = "0123456789"
	AlphabetEn        = "abcdefghijklmnopqrstuvwxyz"
	AlphabetRu        = "абвгдеёжзийклмнопрстуфхцчшщъыьэюя"
	AlphabetUa        = "абвгдеєжзиіїйклмнопрстуфхцчшщьюя"
	AlphabetPunct     = `~!@#$%^&*()_-+={}[];:'"|\<>,./?`
	AlphabetSpace     = " "
	AlphabetNonAlpha  = AlphabetNum + AlphabetPunct + AlphabetSpace
	DefaultAlphabetRu = AlphabetEn + AlphabetNum + AlphabetRu + AlphabetSpace
)

var (
	dictEn = newDict(AlphabetEn + AlphabetNonAlpha)
	dictRu = newDict(AlphabetRu + AlphabetNonAlpha)
	dictUa = newDict(AlphabetUa + AlphabetNonAlpha)
	//dictPunct = newDict(AlphabetPunct)
)
