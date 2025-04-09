package metaphone

var (
	// voiced: muffled
	mUa1 = map[rune]rune{
		'б': 'п',
		'з': 'с',
		'д': 'т',
		'в': 'ф',
		'г': 'к',
	}

	// Consonants except Л, М, Н, Р
	mUa2 = map[rune]bool{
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
	mUa3 = map[rune]bool{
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

func MetaphoneUa(rs []rune) []rune {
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
				if _, ok := mUa3[r]; ok {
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
		case 'ї':
			res = append(res, 'і')
			continue
		case 'о', 'я':
			res = append(res, 'а')
			continue
		case 'е', 'є':
			res = append(res, 'и')
			continue
		}

		if i == l {
			res = append(res, makeDeafConsonantUa(r))
			continue
		}

		rr := rs[i]
		if _, ok := mUa2[rr]; ok {
			res = append(res, makeDeafConsonantUa(r))
		} else {
			res = append(res, r)
		}
	}

	return res
}

func makeDeafConsonantUa(r rune) rune {
	res, replaced := mUa1[r]
	if replaced {
		return res
	}

	return r
}

func AllUa(runes []rune) bool {
	return dictUa.IsValid(runes)
}
