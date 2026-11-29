package censor

// HasNameTag сообщает, помечено ли слово лемматизатором как имя собственное:
// теги OpenCorpora Name (личное имя), Surn (фамилия), Patr (отчество),
// Geox (топоним), Orgn (организация), Init (инициалы). Единый разбор для скана
// карты книги и Цензора правок (D-038): копии списков в cast и workshop
// расходились при правке одной из них.
func HasNameTag(tags []string) bool {
	for _, t := range tags {
		switch t {
		case "Name", "Surn", "Patr", "Geox", "Orgn", "Init":
			return true
		}
	}
	return false
}
