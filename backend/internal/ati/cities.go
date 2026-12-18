package ati

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// cityNames локальный базовый словарь популярных транспортных узлов ATI.SU для мгновенного резолвинга CityId
var cityNames = map[int]string{
	1:    "Санкт-Петербург",
	9:    "Астрахань",
	10:   "Архангельск",
	11:   "Арзамас",
	13:   "Барнаул",
	14:   "Бийск",
	20:   "Брянск",
	30:   "Вологда",
	36:   "Волгоград",
	40:   "Воронеж",
	50:   "Владимир",
	55:   "Гатчина",
	60:   "Екатеринбург",
	61:   "Елабуга",
	70:   "Иваново",
	71:   "Иркутск",
	72:   "Ижевск",
	80:   "Казань",
	89:   "Киров",
	100:  "Кемерово",
	106:  "Клин",
	107:  "Коломна",
	110:  "Кострома",
	116:  "Красноярск",
	120:  "Краснодар",
	130:  "Курск",
	135:  "Нижний Новгород",
	136:  "Нижний Тагил",
	138:  "Великий Новгород",
	140:  "Липецк",
	143:  "Мурманск",
	148:  "Магнитогорск",
	160:  "Новороссийск",
	170:  "Новосибирск",
	175:  "Омск",
	179:  "Оренбург",
	180:  "Орёл",
	182:  "Пермь",
	190:  "Пенза",
	195:  "Петрозаводск",
	198:  "Псков",
	200:  "Ростов-на-Дону",
	204:  "Ставрополь",
	206:  "Рязань",
	220:  "Самара",
	221:  "Саратов",
	222:  "Саранск",
	230:  "Смоленск",
	232:  "Сыктывкар",
	240:  "Сочи",
	242:  "Сургут",
	250:  "Тамбов",
	251:  "Тверь",
	253:  "Тольятти",
	258:  "Томск",
	260:  "Тула",
	265:  "Тюмень",
	269:  "Чебоксары",
	270:  "Челябинск",
	271:  "Череповец",
	280:  "Чита",
	283:  "Ульяновск",
	286:  "Уфа",
	288:  "Улан-Удэ",
	290:  "Ярославль",
	973:  "Салехард",
	1004: "Алматы",
	1005: "Актобе",
	1010: "Днепр",
	1012: "Витебск",
	1013: "Гомель",
	1014: "Винница",
	1020: "Донецк",
	1021: "Новый Уренгой",
	1024: "Сысерть",
	1025: "Чайковский",
	3071: "Хабаровск",
	3073: "Владивосток",
	3611: "Москва",
}

// CitySearchResult результат поиска города для автокомплита
type CitySearchResult struct {
	CityID   int    `json:"city_id"`
	CityName string `json:"city_name"`
	Score    int    `json:"score,omitempty"`
}

var (
	citiesMu        sync.RWMutex
	citiesLoaded    bool
	citiesCacheMap  = make(map[int]string)
	citiesByNameMap = make(map[string]int)
	citiesList      []CitySearchResult
)

// InitCitiesCache загружает справочник городов ATI (cities_cache.json, 160 460 записей)
func InitCitiesCache(customPath string) (int, error) {
	citiesMu.Lock()
	defer citiesMu.Unlock()

	var candidatePaths []string
	if customPath != "" {
		candidatePaths = append(candidatePaths, customPath)
		candidatePaths = append(candidatePaths, filepath.Join("..", customPath))
		candidatePaths = append(candidatePaths, filepath.Join("..", "..", customPath))
		candidatePaths = append(candidatePaths, filepath.Join("..", "..", "..", customPath))
	}

	candidatePaths = append(candidatePaths,
		"assets/cities_cache.json",
		"../assets/cities_cache.json",
		"../../assets/cities_cache.json",
		"../../../assets/cities_cache.json",
		"backend/assets/cities_cache.json",
		filepath.Join(os.Getenv("DOCLOGISTA_ASSETS_DIR"), "cities_cache.json"),



	)

	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidatePaths = append(candidatePaths,
			filepath.Join(exeDir, "assets", "cities_cache.json"),
			filepath.Join(exeDir, "..", "assets", "cities_cache.json"),
			filepath.Join(exeDir, "..", "..", "assets", "cities_cache.json"),
		)
	}

	var foundPath string
	for _, p := range candidatePaths {
		if p == "" {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			foundPath = p
			break
		}
	}

	if foundPath == "" {
		// Заполняем дефолтным словарём
		for id, name := range cityNames {
			citiesCacheMap[id] = name
			citiesByNameMap[cleanCityLookupKey(name)] = id
		}
		return len(cityNames), nil
	}

	data, err := os.ReadFile(foundPath)
	if err != nil {
		return 0, fmt.Errorf("failed to read cities cache file %s: %w", foundPath, err)
	}

	rawMap := make(map[string]string)
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return 0, fmt.Errorf("failed to parse cities cache json: %w", err)
	}

	citiesCacheMap = make(map[int]string, len(rawMap))
	citiesByNameMap = make(map[string]int, len(rawMap))
	citiesList = make([]CitySearchResult, 0, len(rawMap))

	// 1. Сначала индексируем точные имена из кэша
	for k, name := range rawMap {
		id, err := strconv.Atoi(k)
		if err != nil {
			continue
		}
		cleanName := strings.TrimSpace(name)
		citiesCacheMap[id] = cleanName
		lookupKey := cleanCityLookupKey(cleanName)
		if lookupKey != "" {
			if !strings.Contains(cleanName, ",") || citiesByNameMap[lookupKey] == 0 {
				citiesByNameMap[lookupKey] = id
			}
		}

		citiesList = append(citiesList, CitySearchResult{
			CityID:   id,
			CityName: cleanName,
		})
	}

	// 2. Для базовых имен (отрезав область), заполняем только если ключ еще не занят
	for _, c := range citiesList {
		baseName := extractBaseCityName(c.CityName)
		if baseName != "" {
			baseKey := cleanCityLookupKey(baseName)
			if baseKey != "" && citiesByNameMap[baseKey] == 0 {
				citiesByNameMap[baseKey] = c.CityID
			}
		}
	}

	// 3. Авторитетные федеральные узлы cityNames ВСЕГДА имеют высший приоритет
	for id, name := range cityNames {
		citiesCacheMap[id] = name
		lk := cleanCityLookupKey(name)
		citiesByNameMap[lk] = id
		baseKey := cleanCityLookupKey(extractBaseCityName(name))
		if baseKey != "" {
			citiesByNameMap[baseKey] = id
		}
	}

	citiesLoaded = true
	return len(citiesCacheMap), nil
}

func ensureCitiesLoaded() {
	citiesMu.RLock()
	loaded := citiesLoaded
	citiesMu.RUnlock()
	if !loaded {
		_, _ = InitCitiesCache("")
	}
}

// ResolveCityName возвращает читаемое название города по CityId биржи ATI.SU
func ResolveCityName(cityID int) string {
	if cityID <= 0 {
		return "Не указан"
	}

	ensureCitiesLoaded()

	citiesMu.RLock()
	defer citiesMu.RUnlock()

	if name, ok := citiesCacheMap[cityID]; ok && name != "" {
		return name
	}
	if name, ok := cityNames[cityID]; ok {
		return name
	}
	return fmt.Sprintf("Город #%d", cityID)
}

// CleanCityString нормализует строку города. Если строка имеет вид "Город #1254", резолвит её в человеческое имя.
func CleanCityString(rawCity string) string {
	raw := strings.TrimSpace(rawCity)
	if raw == "" {
		return raw
	}
	if strings.HasPrefix(raw, "Город #") {
		numStr := strings.TrimPrefix(raw, "Город #")
		if id, err := strconv.Atoi(numStr); err == nil {
			resolved := ResolveCityName(id)
			if !strings.HasPrefix(resolved, "Город #") {
				return resolved
			}
		}
	}
	return raw
}

// FindCityID находит CityId биржи ATI.SU по названию города
func FindCityID(cityName string) int {
	cleanName := strings.TrimSpace(cityName)
	if cleanName == "" {
		return 0
	}

	ensureCitiesLoaded()

	citiesMu.RLock()
	defer citiesMu.RUnlock()

	key := cleanCityLookupKey(cleanName)
	if id, ok := citiesByNameMap[key]; ok {
		return id
	}

	// Попробуем отрезать суффиксы " г.", " с.", " д."
	base := extractBaseCityName(cleanName)
	if id, ok := citiesByNameMap[cleanCityLookupKey(base)]; ok {
		return id
	}

	return 0
}

// LookupCities ищет города по подстроке с ранжированием по релевантности
func LookupCities(query string, limit int) []CitySearchResult {
	cleanQ := strings.TrimSpace(query)
	if len([]rune(cleanQ)) < 2 {
		return []CitySearchResult{}
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}

	ensureCitiesLoaded()

	citiesMu.RLock()
	defer citiesMu.RUnlock()

	normQ := cleanCityLookupKey(cleanQ)
	if len([]rune(normQ)) < 2 {
		return []CitySearchResult{}
	}

	type scoredCity struct {
		city  CitySearchResult
		score int
	}
	var matches []scoredCity

	for _, c := range citiesList {
		normName := cleanCityLookupKey(c.CityName)
		score := 0
		if normName == normQ {
			score = 100
		} else if strings.HasPrefix(normName, normQ) {
			score = 80
		} else {
			// Проверяем совпадение с базовым именем города (без области и типа нас.пункта)
			base := cleanCityLookupKey(extractBaseCityName(c.CityName))
			if base == normQ {
				score = 95
			} else if strings.HasPrefix(base, normQ) {
				score = 75
			} else if strings.Contains(normName, normQ) {
				score = 40
			} else {
				continue
			}
		}

		matches = append(matches, scoredCity{
			city: CitySearchResult{
				CityID:   c.CityID,
				CityName: c.CityName,
				Score:    score,
			},
			score: score,
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].score != matches[j].score {
			return matches[i].score > matches[j].score
		}
		return len(matches[i].city.CityName) < len(matches[j].city.CityName)
	})

	if len(matches) > limit {
		matches = matches[:limit]
	}

	results := make([]CitySearchResult, len(matches))
	for i, m := range matches {
		results[i] = m.city
	}
	return results
}

func cleanCityLookupKey(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "ё", "е")
	return s
}

func extractBaseCityName(s string) string {
	parts := strings.Split(s, ",")
	first := strings.TrimSpace(parts[0])
	// Отрезаем префиксы типов населенных пунктов
	first = strings.TrimPrefix(first, "г. ")
	first = strings.TrimPrefix(first, "г.")
	first = strings.TrimPrefix(first, "город ")
	first = strings.TrimPrefix(first, "с. ")
	first = strings.TrimPrefix(first, "село ")
	first = strings.TrimPrefix(first, "п. ")
	first = strings.TrimPrefix(first, "пос. ")
	first = strings.TrimPrefix(first, "поселок ")
	first = strings.TrimPrefix(first, "пгт. ")
	first = strings.TrimPrefix(first, "д. ")
	first = strings.TrimPrefix(first, "деревня ")
	first = strings.TrimPrefix(first, "рп. ")
	first = strings.TrimPrefix(first, "ст-ца ")
	first = strings.TrimPrefix(first, "станица ")
	first = strings.TrimPrefix(first, "х. ")
	first = strings.TrimPrefix(first, "хутор ")
	// Отрезаем суффиксы
	first = strings.TrimSuffix(first, " г.")
	first = strings.TrimSuffix(first, " г")
	first = strings.TrimSuffix(first, " г-к")
	first = strings.TrimSuffix(first, " п.")
	first = strings.TrimSuffix(first, " пгт.")
	first = strings.TrimSuffix(first, " с.")
	first = strings.TrimSuffix(first, " д.")
	first = strings.TrimSuffix(first, " рп.")
	first = strings.TrimSuffix(first, " ст-ца")
	return strings.TrimSpace(first)
}

