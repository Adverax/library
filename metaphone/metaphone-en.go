package metaphone

func AllEn(runes []rune) bool {
	return dictEn.IsValid(runes)
}
