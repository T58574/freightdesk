package analyzer

import (
	"regexp"
	"strings"
)

// MarketplaceInfo результат детекции маркетплейсов и распределительных центров
type MarketplaceInfo struct {
	Tag             string `json:"tag"`              // "WB", "OZON", "NO_WB", "RC", ""
	Name            string `json:"name"`             // "Wildberries", "Ozon", "НЕ ВБ", "РЦ / Сети"
	Warehouse       string `json:"warehouse"`        // "Коледино", "Хоругвино", "Электросталь", etc.
	Warning         string `json:"warning"`          // Текст предупреждения для водителя/логиста
	IsMarketplace   bool   `json:"is_marketplace"`   // true если это маркетплейс или РЦ
	IsExplicitNoWB  bool   `json:"is_explicit_no_wb"`// true если явно указано "НЕ ВБ"
}

var (
	// Отрицание: логисты прямо пишут "НЕ ВБ", "НЕ WB", "НЕ ОЗОН", чтобы привлечь пугливых водителей
	regExplicitNoWB = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])не\s+(?:вб|wb|озон|ozon|вайлдберриз|вайлдберис|валберис|маркетплейс|рц|склад\s*вб)(?:$|[^а-яёa-z0-9])`)

	// Wildberries
	regWBKeyword = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])(?:вайлдберриз|вайлдберис|валберис|валдберис|wildberries|вб|wb)(?:$|[^а-яёa-z0-9])|склад\s*(?:вб|wb)`)
	regWBHubs    = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])(коледино|электросталь|алексин|подольск\s*вб|обухово\s*вб|белая\s*дача|невинномысск\s*вб|зеленодольск\s*вб|крекшино\s*вб|белый\s*раст\s*вб)(?:$|[^а-яёa-z0-9])`)

	// Ozon
	regOzonKeyword = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])(?:ozon|озон|озончик)(?:$|[^а-яёa-z0-9])|склад\s*(?:озон|ozon)`)
	regOzonHubs    = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])(хоругвино|гривно|софьино|чашниково|пушкино\s*озон|шушары\s*озон|петро-славянка|уткина\s*заводь)(?:$|[^а-яёa-z0-9])`)

	// Яндекс Маркет, Мегамаркет и сетевые РЦ (X5, Магнит)
	regOtherRC = regexp.MustCompile(`(?i)(?:^|[^а-яёa-z0-9])(яндекс\s*маркет|яндекс\.маркет|мегамаркет|сбермегамаркет|распредцентр|распределительный\s*центр|рц\s*магнит|рц\s*пятерочка|рц\s*х5|рц\s*перекресток|рц\s*дикси)(?:$|[^а-яёa-z0-9])`)
)

// DetectMarketplace анализирует наименование груза, примечание и адреса погрузки/выгрузки
func DetectMarketplace(cargoType, note, routeFrom, routeTo string) MarketplaceInfo {
	combined := strings.TrimSpace(cargoType + " " + note + " " + routeFrom + " " + routeTo)
	if combined == "" {
		return MarketplaceInfo{}
	}

	// 1. Проверяем эксплицитное "НЕ ВБ" / "НЕ ОЗОН" в примечании и грузе
	noteAndCargo := cargoType + " " + note
	if regExplicitNoWB.MatchString(noteAndCargo) {
		return MarketplaceInfo{
			Tag:            "NO_WB",
			Name:           "НЕ ВБ (Прямая выгрузка)",
			Warning:        "Заказчик подтвердил: прямая доставка без простоев на РЦ маркетплейсов",
			IsMarketplace:  false,
			IsExplicitNoWB: true,
		}
	}

	// 2. Wildberries
	if regWBKeyword.MatchString(combined) || regWBHubs.MatchString(combined) {
		wh := extractWarehouse(combined, regWBHubs)
		if wh == "" && strings.Contains(strings.ToLower(combined), "коледино") {
			wh = "Коледино"
		} else if wh == "" && strings.Contains(strings.ToLower(combined), "электросталь") {
			wh = "Электросталь"
		} else if wh == "" && strings.Contains(strings.ToLower(combined), "алексин") {
			wh = "Алексин"
		}

		whText := ""
		if wh != "" {
			whText = " (РЦ " + wh + ")"
		}

		return MarketplaceInfo{
			Tag:           "WB",
			Name:          "Wildberries" + whText,
			Warehouse:     wh,
			Warning:       "Выгрузка на склад WB: возможны электронные очереди, слоты и платные простои",
			IsMarketplace: true,
		}
	}

	// 3. Ozon
	if regOzonKeyword.MatchString(combined) || regOzonHubs.MatchString(combined) {
		wh := extractWarehouse(combined, regOzonHubs)
		if wh == "" && strings.Contains(strings.ToLower(combined), "хоругвино") {
			wh = "Хоругвино"
		} else if wh == "" && strings.Contains(strings.ToLower(combined), "гривно") {
			wh = "Гривно"
		} else if wh == "" && strings.Contains(strings.ToLower(combined), "софьино") {
			wh = "Софьино"
		}

		whText := ""
		if wh != "" {
			whText = " (РЦ " + wh + ")"
		}

		return MarketplaceInfo{
			Tag:           "OZON",
			Name:          "Ozon" + whText,
			Warehouse:     wh,
			Warning:       "Выгрузка на склад Ozon: требуется тайм-слот и пропуск водителя",
			IsMarketplace: true,
		}
	}

	// 4. Прочие маркетплейсы и сетевые РЦ
	if regOtherRC.MatchString(combined) {
		matched := regOtherRC.FindString(combined)
		return MarketplaceInfo{
			Tag:           "RC",
			Name:          "Сетевой РЦ (" + strings.TrimSpace(matched) + ")",
			Warning:       "Выгрузка в распределительный центр торговой сети: строгие требования к паллетам и времени прибытия",
			IsMarketplace: true,
		}
	}

	return MarketplaceInfo{}
}

func extractWarehouse(text string, re *regexp.Regexp) string {
	match := re.FindStringSubmatch(text)
	if len(match) > 1 && match[1] != "" {
		res := strings.TrimSpace(match[1])
		// Капитализируем первую букву
		if len(res) > 0 {
			res = strings.ToUpper(res[:1]) + strings.ToLower(res[1:])
		}
		return res
	}
	return ""
}
