package metaphone

var (
	// voiced: muffled
	mRu1 = map[rune]rune{
		'б': 'п',
		'з': 'с',
		'д': 'т',
		'в': 'ф',
		'г': 'к',
	}

	// Consonants except Л, М, Н, Р
	mRu2 = map[rune]bool{
		'б': true,
		'в': true,
		'г': true,
		'д': true,
		'ж': true,
		'з': true,
		'й': true,
		'к': true,
		'п': true,
		'с': true,
		'т': true,
		'ф': true,
		'х': true,
		'ц': true,
		'ч': true,
		'ш': true,
		'щ': true,
	}

	// All consonants
	mRu3 = map[rune]bool{
		'б': true,
		'в': true,
		'г': true,
		'д': true,
		'ж': true,
		'з': true,
		'й': true,
		'к': true,
		'л': true,
		'м': true,
		'н': true,
		'п': true,
		'р': true,
		'с': true,
		'т': true,
		'ф': true,
		'х': true,
		'ц': true,
		'ч': true,
		'ш': true,
		'щ': true,
	}
)

func MetaphoneRu(rs []rune) []rune {
	res := make([]rune, 0, len(rs))
	i := 0
	l := len(rs)
	for i < l {
		r := rs[i]
		i++

		if i < l {
			switch r {
			case 'й', 'и':
				switch rs[i] {
				case 'о', 'е':
					res = append(res, 'и')
					i++
					continue
				}
			case 'т', 'д':
				if rs[i] == 'с' {
					res = append(res, 'ц')
					i++
					continue
				}
			}

			if r == rs[i] {
				if _, ok := mRu3[r]; ok {
					res = append(res, r)
					i++
					continue
				}
			}
		}

		switch r {
		case 'ь':
			continue
		case 'ю':
			res = append(res, 'у')
			continue
		case 'о', 'ы', 'я':
			res = append(res, 'а')
			continue
		case 'е', 'ё', 'э':
			res = append(res, 'и')
			continue
		}

		if i == l {
			res = append(res, makeDeafConsonantRu(r))
			continue
		}

		rr := rs[i]
		if _, ok := mRu2[rr]; ok {
			res = append(res, makeDeafConsonantRu(r))
		} else {
			res = append(res, r)
		}
	}

	return res
}

func makeDeafConsonantRu(r rune) rune {
	res, replaced := mRu1[r]
	if replaced {
		return res
	}

	return r
}

func AllRu(runes []rune) bool {
	return dictRu.IsValid(runes)
}
