package metaphone

type Layout map[rune]rune

func (layout Layout) Translate(runes []rune) []rune {
	res := make([]rune, len(runes))
	for i, r := range runes {
		if ch, ok := layout[r]; ok {
			res[i] = ch
		} else {
			res[i] = r
		}
	}

	return res
}

var (
	layoutEn2RuKeyboard = Layout{
		'q':   'й',
		'w':   'ц',
		'e':   'у',
		'r':   'к',
		't':   'е',
		'y':   'н',
		'u':   'г',
		'i':   'ш',
		'o':   'щ',
		'p':   'з',
		'[':   'х',
		']':   'ъ',
		'a':   'ф',
		's':   'ы',
		'd':   'в',
		'f':   'а',
		'g':   'п',
		'h':   'р',
		'j':   'о',
		'k':   'л',
		'l':   'д',
		';':   'ж',
		0x027: 'э',
		'z':   'я',
		'x':   'ч',
		'c':   'с',
		'v':   'м',
		'b':   'и',
		'n':   'т',
		'm':   'ь',
		',':   'б',
		'.':   'ю',
		':':   'ж',
		'"':   'э',
		'<':   'б',
		'>':   'ю',
		'`':   'ё',
		'~':   'ё',
		//`ї`:
		//є
	}
	layoutEn2UaKeyboard = Layout{
		'q':   'й',
		'w':   'ц',
		'e':   'у',
		'r':   'к',
		't':   'е',
		'y':   'н',
		'u':   'г',
		'i':   'ш',
		'o':   'щ',
		'p':   'з',
		'[':   'х',
		']':   'ї',
		'a':   'ф',
		's':   'і',
		'd':   'в',
		'f':   'а',
		'g':   'п',
		'h':   'р',
		'j':   'о',
		'k':   'л',
		'l':   'д',
		';':   'ж',
		0x027: 'э',
		'z':   'я',
		'x':   'ч',
		'c':   'с',
		'v':   'м',
		'b':   'и',
		'n':   'т',
		'm':   'ь',
		',':   'б',
		'.':   'ю',
		':':   'ж',
		'"':   'є',
		'<':   'б',
		'>':   'ю',
	}

	layoutRu2UaKeyboard = Layout{}
	layoutUa2RuKeyboard = Layout{}

	layoutRu2UaPhonetic = Layout{
		'а': 'а',
		'б': 'б',
		'в': 'в',
		'г': 'г',
		'д': 'д',
		'е': 'є',
		'ё': ' ',
		'ж': 'ж',
		'з': 'з',
		'и': 'і',
		'й': 'й',
		'к': 'к',
		'л': 'л',
		'м': 'м',
		'н': 'н',
		'о': 'о',
		'п': 'п',
		'р': 'р',
		'с': 'с',
		'т': 'т',
		'у': 'у',
		'ф': 'ф',
		'х': 'х',
		'ц': 'ц',
		'ч': 'ч',
		'ш': 'ш',
		'щ': 'щ',
		'ъ': ' ',
		'ы': 'и',
		'ь': 'ь',
		'э': 'е',
		'ю': 'ю',
		'я': 'я',
	}

	layoutUa2RuPhonetic = Layout{
		'а': 'а',
		'б': 'б',
		'в': 'в',
		'г': 'г',
		'д': 'д',
		'е': 'э',
		'є': 'е',
		'ж': 'ж',
		'з': 'з',
		'и': 'ы',
		'і': 'и',
		'ї': ' ',
		'й': 'й',
		'к': 'к',
		'л': 'л',
		'м': 'м',
		'н': 'н',
		'о': 'о',
		'п': 'п',
		'р': 'р',
		'с': 'с',
		'т': 'т',
		'у': 'у',
		'ф': 'ф',
		'х': 'х',
		'ц': 'ц',
		'ч': 'ч',
		'ш': 'ш',
		'щ': 'щ',
		'ь': 'ь',
		'ю': 'ю',
		'я': 'я',
	}
)

func init() {
	for k, ru := range layoutEn2RuKeyboard {
		if ua, ok := layoutEn2UaKeyboard[k]; ok {
			layoutRu2UaKeyboard[ru] = ua
			layoutUa2RuKeyboard[ua] = ru
		}
	}
}

func KeyboardRu2Ua(runes []rune) []rune {
	return layoutRu2UaKeyboard.Translate(runes)
}

func KeyboardUa2Ru(runes []rune) []rune {
	return layoutUa2RuKeyboard.Translate(runes)
}

func KeyboardEn2Ru(runes []rune) []rune {
	return layoutEn2RuKeyboard.Translate(runes)
}

func KeyboardEn2Ua(runes []rune) []rune {
	return layoutEn2UaKeyboard.Translate(runes)
}

func PhoneticRu2Ua(runes []rune) []rune {
	return layoutRu2UaPhonetic.Translate(runes)
}

func PhoneticUa2Ru(runes []rune) []rune {
	return layoutUa2RuPhonetic.Translate(runes)
}
