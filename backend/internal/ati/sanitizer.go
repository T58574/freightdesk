package ati

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var (
	// Контактные данные
	emailRegex  = regexp.MustCompile(`(?i)[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}`)
	urlRegex    = regexp.MustCompile(`(?i)(https?://|www\.|t\.me/|@[a-z0-9_]{5,})[^\s]+`)
	phoneRegex1 = regexp.MustCompile(`(?:\+7|8)[\s\-\(]*\d{3}[\s\-\)]*\d{3}[\s\-]*\d{2}[\s\-]*\d{2}`)
	phoneRegex2 = regexp.MustCompile(`(?:\+7|8)\d{10}`)

	// Юридические названия контрагента и заводов (маскирование)
	companyNameRegex = regexp.MustCompile(`(?i)(ООО|ЗАО|ПАО|АО|ИП)\s+["«][^"»]+["»]`)
	plantNameRegex   = regexp.MustCompile(`(?i)завод[а-я\s"«]+(?:им\.|№)?[\w\s"»]+`)

	// Запрещенные политикой ATI.SU фразы и триггеры
	timeUnits = `(?:часов|часа|часиков|час|ч|суток|сутки|сут|дней|дня|день|дн)`

	regTransitDetailed = regexp.MustCompile(`(?i)\d+(?:[.,]\d+)?(?:\s*-\s*\d+)?\s*` + timeUnits + `?\.?\s*(?:транзит[\p{L}]*|тарнзит[\p{L}]*)`)
	regTransitPrefix   = regexp.MustCompile(`(?i)(?:транзит[\p{L}]*|тарнзит[\p{L}]*)(?:\s+(?:время|срок|период))?\s*[:=-]?\s*\d+(?:[.,]\d+)?(?:\s*-\s*\d+)?\s*` + timeUnits + `?\.?`)
	regTravelTime      = regexp.MustCompile(`(?i)(?:время\s+в\s+пути|срок\s+доставки|время\s+доставки)\s*[:=-]?\s*\d+(?:[.,]\d+)?(?:\s*-\s*\d+)?\s*` + timeUnits + `?\.?`)
	regCrew            = regexp.MustCompile(`(?i)(?:в\s+)?(?:\d+|два|двое)\s*(?:водител[\p{L}]*|водил[\p{L}]*)|(?:двойной\s+)?экипаж[\p{L}]*`)
	regExpress         = regexp.MustCompile(`(?i)экспресс(?:[- ]доставка)?`)
	regRoundTrip       = regexp.MustCompile(`(?i)кругорейс[\p{L}]*|туда[- ]обратно|туда\s+и\s+обратно`)
	regADR             = regexp.MustCompile(`(?i)\badr(?:\s*\d+)?\b|[аА][дД][рР](?:\s*\d+)?\b|класс\s+опасности(?:\s*\d+)?`)
	regDeadlines       = regexp.MustCompile(`(?i)(?:ближе\s+к|строго\s+до|к)\s+\d+\s*(?:числа|числу)?`)
	regGeneralTransit  = regexp.MustCompile(`(?i)транзитное\s+время|время\s+в\s+пути|транзит[\p{L}]*|тарнзит[\p{L}]*`)

	// Префиксы донора и служебные маркеры
	regDonorPrefix = regexp.MustCompile(`(?i)^(?:донор|donor)[:\s]*`)
	regAtiIDInName = regexp.MustCompile(`(?i)\(?\b(?:Код\s*ATI|ATI\s*код|ID\s*ATI|ATI\s*ID|Код|ID|Заявка\s*ATI\s*№?)\b[:\s]*\w+\)?`)
	nonDigitsRegex = regexp.MustCompile(`\D`)

	// Лишние пробелы и знаки препинания
	multiSpaceRegex = regexp.MustCompile(`\s{2,}`)
	punctRegex1     = regexp.MustCompile(`[\s,;]*([,.;])[\s,;]*`)
	multiPunctRegex = regexp.MustCompile(`([.,;])\s*([.,;])`)
)

// SanitizeNoteDetailed выполняет полную очистку примечания для биржи ATI.SU по официальным правилам.
// Возвращает:
// 1. publicNote — безопасный публичный текст без транзита, экипажа, кругорейсов, контактов и ADR
// 2. internalNote — конфиденциальный комментарий для внутреннего CRM с вырезанными данными
func SanitizeNoteDetailed(rawNotes string) (publicNote string, internalNote string) {
	trimmed := strings.TrimSpace(rawNotes)
	if trimmed == "" {
		return "", ""
	}

	var extractedContacts []string
	var extractedViolations []string

	text := trimmed

	// 1. Извлечение и удаление email
	for _, m := range emailRegex.FindAllString(text, -1) {
		mStr := strings.TrimSpace(m)
		if mStr != "" && !containsStr(extractedContacts, mStr) {
			extractedContacts = append(extractedContacts, mStr)
		}
	}
	text = emailRegex.ReplaceAllString(text, "")

	// 2. Извлечение и удаление веб-ссылок
	for _, m := range urlRegex.FindAllString(text, -1) {
		mStr := strings.TrimSpace(m)
		if mStr != "" && !containsStr(extractedContacts, mStr) {
			extractedContacts = append(extractedContacts, mStr)
		}
	}
	text = urlRegex.ReplaceAllString(text, "")

	// 3. Извлечение и удаление телефонов
	for _, m := range phoneRegex1.FindAllString(text, -1) {
		mStr := strings.TrimSpace(m)
		if mStr != "" && !containsStr(extractedContacts, mStr) {
			extractedContacts = append(extractedContacts, mStr)
		}
	}
	text = phoneRegex1.ReplaceAllString(text, "")

	for _, m := range phoneRegex2.FindAllString(text, -1) {
		mStr := strings.TrimSpace(m)
		if mStr != "" && !containsStr(extractedContacts, mStr) {
			extractedContacts = append(extractedContacts, mStr)
		}
	}
	text = phoneRegex2.ReplaceAllString(text, "")

	// 4. Маскирование наименований юрлиц заказчика и заводов
	text = companyNameRegex.ReplaceAllString(text, "[ГРУЗОВЛАДЕЛЕЦ]")
	text = plantNameRegex.ReplaceAllString(text, "[МЕСТО ПОГРУЗКИ]")

	// 5. Обработка запрещенных регулярок политики ATI
	forbiddenPatterns := []*regexp.Regexp{
		regTransitDetailed,
		regTransitPrefix,
		regTravelTime,
		regCrew,
		regExpress,
		regRoundTrip,
		regADR,
		regDeadlines,
		regGeneralTransit,
	}

	for _, rx := range forbiddenPatterns {
		matches := rx.FindAllString(text, -1)
		for _, m := range matches {
			mStr := strings.TrimSpace(m)
			if mStr != "" && !containsStr(extractedViolations, mStr) {
				extractedViolations = append(extractedViolations, mStr)
			}
		}
		text = rx.ReplaceAllString(text, "")
	}

	// 6. Очистка пунктуации и форматирование
	text = punctRegex1.ReplaceAllString(text, "$1 ")
	for i := 0; i < 3; i++ {
		text = multiPunctRegex.ReplaceAllString(text, "$1 ")
	}
	text = multiSpaceRegex.ReplaceAllString(text, " ")
	text = strings.Trim(text, " ,;:-")

	// Делаем первую букву заглавной
	if text != "" {
		runes := []rune(text)
		runes[0] = unicode.ToUpper(runes[0])
		text = string(runes)
	}

	// 7. Сборка внутреннего конфиденциального комментария
	var internalParts []string
	if len(extractedViolations) > 0 {
		internalParts = append(internalParts, fmt.Sprintf("Условия рейса: %s", strings.Join(extractedViolations, ", ")))
	}
	if len(extractedContacts) > 0 {
		internalParts = append(internalParts, fmt.Sprintf("Контакты донора: %s", strings.Join(extractedContacts, ", ")))
	}

	return text, strings.Join(internalParts, " | ")
}

// SanitizeNotes обратная совместимость: возвращает безопасный публичный текст для ATI.SU
func SanitizeNotes(rawNotes string) string {
	pub, _ := SanitizeNoteDetailed(rawNotes)
	return pub
}

// CalculateMargin вычисляет экспедиторскую маржу в рублях и процентах
func CalculateMargin(donorRate, ourRate float64) (marginRub float64, marginPercent float64) {
	marginRub = donorRate - ourRate
	if donorRate > 0 {
		marginPercent = (marginRub / donorRate) * 100.0
	}
	return marginRub, marginPercent
}

func containsStr(list []string, item string) bool {
	for _, x := range list {
		if strings.EqualFold(x, item) {
			return true
		}
	}
	return false
}

// FormatRateWithNDS форматирует ставку с НДС для внутреннего комментария ATI (компактные уровни 0, 1, 2)
func FormatRateWithNDS(rateVal float64, compact int) string {
	if rateVal <= 0 {
		return ""
	}
	rInt := int64(rateVal)
	if float64(rInt) == rateVal {
		fNum := formatIntSpaces(rInt)
		if compact == 0 {
			return fmt.Sprintf("Ставка: %s с НДС", fNum)
		} else if compact == 1 {
			return fmt.Sprintf("%s с НДС", fNum)
		} else {
			if rInt >= 1000 && rInt%1000 == 0 {
				return fmt.Sprintf("%dт с НДС", rInt/1000)
			}
			return fmt.Sprintf("%s с НДС", fNum)
		}
	}
	fNum := fmt.Sprintf("%.2f", rateVal)
	if compact == 0 {
		return fmt.Sprintf("Ставка: %s с НДС", fNum)
	}
	return fmt.Sprintf("%s с НДС", fNum)
}

func formatIntSpaces(n int64) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var res []rune
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			res = append(res, ' ')
		}
		res = append(res, r)
	}
	return string(res)
}

// isExistingDonorHeader определяет, является ли строка старым заголовком/контактом/ставкой донора
func isExistingDonorHeader(line, firmName, atiID, lName, lPhone string, rateVal float64) bool {
	lLower := strings.ToLower(strings.TrimSpace(line))

	// 1. Фирма или код ATI
	if atiID != "" && strings.Contains(lLower, strings.ToLower(atiID)) {
		return true
	}
	if len(firmName) >= 4 {
		cleanF := strings.ToLower(strings.Trim(firmName, "()\"'"))
		cleanL := strings.Trim(lLower, "()\"'")
		if strings.Contains(cleanF, cleanL) || strings.Contains(cleanL, cleanF) {
			return true
		}
	}
	if strings.HasPrefix(lLower, "донор:") || strings.HasPrefix(lLower, "донор ") {
		return true
	}

	// 2. Шапка контактов или телефон
	if strings.HasPrefix(lLower, "контакт:") {
		return true
	}
	pDigits := nonDigitsRegex.ReplaceAllString(lPhone, "")
	lDigits := nonDigitsRegex.ReplaceAllString(lLower, "")
	if len(pDigits) >= 7 && strings.Contains(lDigits, pDigits) {
		return true
	}
	if len(lName) >= 3 && strings.Contains(lLower, strings.ToLower(lName)) {
		return true
	}

	// 3. Шапка ставки донора
	if rateVal > 0 {
		rInt := int64(rateVal)
		rTh := rInt / 1000
		rSp := strings.ToLower(formatIntSpaces(rInt))
		if strings.HasPrefix(lLower, "ставка:") || strings.Contains(lLower, "с ндс") || strings.Contains(lLower, "без ндс") {
			if strings.Contains(lDigits, fmt.Sprintf("%d", rInt)) || strings.Contains(lDigits, fmt.Sprintf("%d", rTh)) || strings.Contains(lLower, rSp) {
				return true
			}
		}
	}

	return false
}

// BuildDonorInternalComment формирует структурированный внутренний комментарий для ATI.SU
// с жестким лимитом ровно до 128 символов (стандарт валидации ATI.SU API).
func BuildDonorInternalComment(
	donorFirmName, logistName, logistPhone, logistEmail, donorAtiID string,
	donorRateNDS float64,
	existingComment string,
) string {
	firmStr := strings.TrimSpace(donorFirmName)
	firmStr = regDonorPrefix.ReplaceAllString(firmStr, "")
	firmStr = regAtiIDInName.ReplaceAllString(firmStr, "")
	firmStr = multiSpaceRegex.ReplaceAllString(firmStr, " ")
	firmStr = strings.Trim(firmStr, " ,;/-–—")
	cleanAtiID := strings.TrimSpace(donorAtiID)

	lName := strings.TrimSpace(logistName)
	lPhone := strings.TrimSpace(logistPhone)
	lEmail := strings.TrimSpace(logistEmail)

	existingClean := regAtiIDInName.ReplaceAllString(strings.TrimSpace(existingComment), "")
	var preservedLines []string

	if existingClean != "" {
		lines := strings.Split(existingClean, "\n")
		for _, line := range lines {
			lClean := strings.TrimSpace(line)
			if lClean == "" || lClean == "," || lClean == "-" || lClean == ";" || lClean == "/" || lClean == "|" || lClean == "." {
				continue
			}
			if isExistingDonorHeader(lClean, firmStr, cleanAtiID, lName, lPhone, donorRateNDS) {
				continue
			}
			lClean = regDonorPrefix.ReplaceAllString(lClean, "")
			lClean = strings.TrimSpace(lClean)
			if lClean != "" {
				preservedLines = append(preservedLines, lClean)
			}
		}
	}

	var uniquePreserved []string
	for _, pl := range preservedLines {
		plLower := strings.ToLower(pl)
		found := false
		for _, u := range uniquePreserved {
			uLower := strings.ToLower(u)
			if strings.Contains(plLower, uLower) || strings.Contains(uLower, plLower) {
				found = true
				break
			}
		}
		if !found {
			uniquePreserved = append(uniquePreserved, pl)
		}
	}
	userNotes := strings.Join(uniquePreserved, "\n")

	assemble := func(level int) string {
		fLine := firmStr
		var cLine string
		if level == 0 {
			var cItems []string
			if lName != "" {
				cItems = append(cItems, lName)
			}
			if lPhone != "" {
				cItems = append(cItems, "Тел: "+lPhone)
			}
			if lEmail != "" {
				cItems = append(cItems, "Email: "+lEmail)
			}
			if len(cItems) > 0 {
				cLine = "Контакт: " + strings.Join(cItems, " | ")
			}
		} else if level == 1 {
			var cItems []string
			if lName != "" {
				cItems = append(cItems, lName)
			}
			if lPhone != "" {
				cItems = append(cItems, lPhone)
			}
			if lEmail != "" && lPhone == "" {
				cItems = append(cItems, lEmail)
			}
			if len(cItems) > 0 {
				cLine = "Контакт: " + strings.Join(cItems, " | ")
			}
		} else {
			if lName != "" && lPhone != "" {
				cLine = fmt.Sprintf("%s: %s", lName, lPhone)
			} else if lPhone != "" {
				cLine = "Тел: " + lPhone
			} else if lName != "" {
				cLine = lName
			}
		}

		rLine := FormatRateWithNDS(donorRateNDS, level)

		var blocks []string
		if fLine != "" {
			blocks = append(blocks, fLine)
		}
		if cLine != "" {
			blocks = append(blocks, cLine)
		}
		if rLine != "" {
			blocks = append(blocks, rLine)
		}

		prefix := strings.Join(blocks, "\n")
		if userNotes == "" {
			return prefix
		}
		if prefix == "" {
			return userNotes
		}
		return prefix + "\n" + userNotes
	}

	res := assemble(0)
	if len([]rune(res)) > 128 {
		res = assemble(1)
	}
	if len([]rune(res)) > 128 {
		res = assemble(2)
	}
	if len([]rune(res)) > 128 {
		fLine := firmStr
		cLine := ""
		if lName != "" && lPhone != "" {
			cLine = fmt.Sprintf("%s: %s", lName, lPhone)
		} else if lPhone != "" {
			cLine = lPhone
		} else {
			cLine = lName
		}
		rLine := FormatRateWithNDS(donorRateNDS, 2)
		var baseBlocks []string
		for _, b := range []string{fLine, cLine, rLine} {
			if b != "" {
				baseBlocks = append(baseBlocks, b)
			}
		}
		basePrefix := strings.Join(baseBlocks, "\n")
		prefixRunes := []rune(basePrefix)
		avail := 128 - len(prefixRunes) - 1
		if avail > 10 && userNotes != "" {
			uRunes := []rune(userNotes)
			if len(uRunes) > avail-3 {
				truncated := string(uRunes[:avail-3]) + "..."
				res = basePrefix + "\n" + truncated
			} else {
				res = basePrefix + "\n" + userNotes
			}
		} else {
			if len(prefixRunes) > 128 {
				res = string(prefixRunes[:128])
			} else {
				res = basePrefix
			}
		}
	}

	runes := []rune(res)
	if len(runes) > 128 {
		return string(runes[:128])
	}
	return res
}

// MergeInternalComments объединяет существующий внутренний комментарий с новыми данными без дублирования
func MergeInternalComments(existing, newTransit string) string {
	exist := strings.TrimSpace(existing)
	newN := strings.TrimSpace(newTransit)
	if newN == "" {
		return exist
	}
	if exist == "" {
		return newN
	}
	if strings.Contains(strings.ToLower(exist), strings.ToLower(newN)) {
		return exist
	}
	return exist + "\n" + newN
}

