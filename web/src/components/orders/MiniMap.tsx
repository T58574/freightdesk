import React, { useState } from 'react';
import { Navigation, ExternalLink, Fuel, Clock, ShieldAlert } from 'lucide-react';

interface MiniMapProps {
  fromCity?: string;
  toCity?: string;
  fromLat?: number;
  fromLon?: number;
  toLat?: number;
  toLon?: number;
  distanceKm?: number;
  travelTime?: string;
  className?: string;
  compact?: boolean;
}

// Справочник координат ключевых транспортно-логистических узлов РФ и СНГ (lat, lon)
const HUB_COORDINATES: Record<string, { lat: number; lon: number }> = {
  москва: { lat: 55.7558, lon: 37.6173 },
  'санкт-петербург': { lat: 59.9343, lon: 30.3351 },
  питер: { lat: 59.9343, lon: 30.3351 },
  спб: { lat: 59.9343, lon: 30.3351 },
  новосибирск: { lat: 55.0084, lon: 82.9357 },
  екатеринбург: { lat: 56.8389, lon: 60.6057 },
  казань: { lat: 55.7887, lon: 49.1221 },
  'нижний новгород': { lat: 56.3269, lon: 44.0059 },
  челябинск: { lat: 55.1644, lon: 61.4368 },
  самара: { lat: 53.1959, lon: 50.1002 },
  омск: { lat: 54.9885, lon: 73.3242 },
  'ростов-на-дону': { lat: 47.2225, lon: 39.7187 },
  ростов: { lat: 47.2225, lon: 39.7187 },
  уфа: { lat: 54.7388, lon: 55.9721 },
  красноярск: { lat: 56.0153, lon: 92.8932 },
  воронеж: { lat: 51.6608, lon: 39.2003 },
  пермь: { lat: 58.0105, lon: 56.2502 },
  волгоград: { lat: 48.708, lon: 44.5133 },
  краснодар: { lat: 45.0355, lon: 38.9753 },
  саратов: { lat: 51.5336, lon: 46.0343 },
  тюмень: { lat: 57.153, lon: 65.5343 },
  тольятти: { lat: 53.5078, lon: 49.4204 },
  барнаул: { lat: 53.3548, lon: 83.7698 },
  ижевск: { lat: 56.8528, lon: 53.2115 },
  махачкала: { lat: 42.9849, lon: 47.5047 },
  хабаровск: { lat: 48.4802, lon: 135.0719 },
  ульяновск: { lat: 54.3142, lon: 48.4031 },
  иркутск: { lat: 52.2871, lon: 104.305 },
  владивосток: { lat: 43.1155, lon: 131.8855 },
  ярославль: { lat: 57.6261, lon: 39.8845 },
  севастополь: { lat: 44.6167, lon: 33.5254 },
  томск: { lat: 56.4977, lon: 84.9744 },
  оренбург: { lat: 51.7682, lon: 55.097 },
  кемерово: { lat: 55.3552, lon: 86.0868 },
  новокузнецк: { lat: 53.7596, lon: 87.1216 },
  рязань: { lat: 54.6292, lon: 39.7366 },
  'набережные челны': { lat: 55.7436, lon: 52.4089 },
  челны: { lat: 55.7436, lon: 52.4089 },
  астрахань: { lat: 46.3497, lon: 48.0408 },
  пенза: { lat: 53.1951, lon: 45.0183 },
  киров: { lat: 58.6035, lon: 49.6679 },
  липецк: { lat: 52.6103, lon: 39.5947 },
  чебоксары: { lat: 56.1439, lon: 47.2489 },
  калининград: { lat: 54.7104, lon: 20.4522 },
  тула: { lat: 54.1931, lon: 37.6173 },
  курск: { lat: 51.7304, lon: 36.1927 },
  ставрополь: { lat: 45.0445, lon: 41.9691 },
  'улан-удэ': { lat: 51.8345, lon: 107.5845 },
  тверь: { lat: 56.8587, lon: 35.9176 },
  магнитогорск: { lat: 53.4186, lon: 58.9733 },
  сочи: { lat: 43.6028, lon: 39.7342 },
  иваново: { lat: 56.9972, lon: 40.9714 },
  брянск: { lat: 53.2424, lon: 34.3639 },
  белгород: { lat: 50.5954, lon: 36.5873 },
  сургут: { lat: 61.254, lon: 73.3962 },
  владимир: { lat: 56.129, lon: 40.4066 },
  чита: { lat: 52.0317, lon: 113.5009 },
  архангельск: { lat: 64.5401, lon: 40.5433 },
  калуга: { lat: 54.5138, lon: 36.2612 },
  смоленск: { lat: 54.7903, lon: 32.0504 },
  череповец: { lat: 59.1323, lon: 37.9082 },
  саранск: { lat: 54.1874, lon: 45.1839 },
  вологда: { lat: 59.2205, lon: 39.8915 },
  владикавказ: { lat: 43.0246, lon: 44.6818 },
  тамбов: { lat: 52.7212, lon: 41.4523 },
  мурманск: { lat: 68.9585, lon: 33.0827 },
  петрозаводск: { lat: 61.7849, lon: 34.3469 },
  кострома: { lat: 57.7665, lon: 40.9269 },
  нальчик: { lat: 43.4981, lon: 43.6189 },
  нижневартовск: { lat: 60.9385, lon: 76.5589 },
  стерлитамак: { lat: 53.63, lon: 55.95 },
  новороссийск: { lat: 44.7154, lon: 37.7619 },
  дзержинск: { lat: 56.2389, lon: 43.4631 },
  таганрог: { lat: 47.2362, lon: 38.8969 },
  комсомольск: { lat: 50.5503, lon: 137.0094 },
  сызрань: { lat: 53.1558, lon: 48.4682 },
  шахты: { lat: 47.7089, lon: 40.2158 },
  братск: { lat: 56.1325, lon: 101.6142 },
  орск: { lat: 51.2294, lon: 58.5383 },
  ангарск: { lat: 52.5444, lon: 103.8883 },
  благовещенск: { lat: 50.2796, lon: 127.5405 },
  сыктывкар: { lat: 61.6688, lon: 50.8357 },
  'старый оскол': { lat: 51.2974, lon: 37.8306 },
  'великий новгород': { lat: 58.5215, lon: 31.2755 },
  новгород: { lat: 58.5215, lon: 31.2755 },
  псков: { lat: 57.8194, lon: 28.3323 },
  бийск: { lat: 52.5364, lon: 85.2072 },
  прокопьевск: { lat: 53.8847, lon: 86.7219 },
  рыбинск: { lat: 58.0484, lon: 38.8584 },
  балаково: { lat: 52.0298, lon: 47.7818 },
  армавир: { lat: 44.9969, lon: 41.1239 },
  северодвинск: { lat: 64.5635, lon: 39.8302 },
  абакан: { lat: 53.7212, lon: 91.4424 },
  'петропавловск-камчатский': { lat: 53.0452, lon: 158.6509 },
  норильск: { lat: 69.3558, lon: 88.1893 },
  уссурийск: { lat: 43.8009, lon: 131.9455 },
  'каменск-уральский': { lat: 56.4185, lon: 61.9317 },
  новочеркасск: { lat: 47.4221, lon: 40.0933 },
  златоуст: { lat: 55.1711, lon: 59.6508 },
  альметьевск: { lat: 54.9014, lon: 52.2978 },
  миасс: { lat: 55.0449, lon: 60.1082 },
  салават: { lat: 53.3625, lon: 55.9242 },
  находка: { lat: 42.8138, lon: 132.8735 },
  электросталь: { lat: 55.7928, lon: 38.4419 },
  коломна: { lat: 55.0939, lon: 38.7783 },
  майкоп: { lat: 44.6078, lon: 40.1058 },
  пятигорск: { lat: 44.0486, lon: 43.0594 },
  кисловодск: { lat: 43.9056, lon: 42.7169 },
  ессентуки: { lat: 44.0441, lon: 42.8606 },
  дербент: { lat: 42.0578, lon: 48.2899 },
  элиста: { lat: 46.3078, lon: 44.2558 },
  кызыл: { lat: 51.7147, lon: 94.4534 },
  магадан: { lat: 59.5638, lon: 150.8085 },
  биробиджан: { lat: 48.7946, lon: 132.9218 },
  якутск: { lat: 62.0355, lon: 129.6755 },
  'южно-сахалинск': { lat: 46.9541, lon: 142.736 },
  орел: { lat: 52.9651, lon: 36.0785 },
  орёл: { lat: 52.9651, lon: 36.0785 },
  минск: { lat: 53.9006, lon: 27.559 },
  брест: { lat: 52.0976, lon: 23.7341 },
  гомель: { lat: 52.4345, lon: 30.9754 },
  гродно: { lat: 53.6688, lon: 23.8295 },
  могилев: { lat: 53.9007, lon: 30.3313 },
  витебск: { lat: 55.1904, lon: 30.2049 },
  алматы: { lat: 43.222, lon: 76.8512 },
  алмаата: { lat: 43.222, lon: 76.8512 },
  астана: { lat: 51.1694, lon: 71.4491 },
  шымкент: { lat: 42.3417, lon: 69.5901 },
  караганда: { lat: 49.8019, lon: 73.1021 },
  актобе: { lat: 50.2839, lon: 57.167 },
  юрга: { lat: 55.7236, lon: 84.8861 },
  подольск: { lat: 55.4312, lon: 37.5458 },
  ногинск: { lat: 55.8553, lon: 38.4419 },
  обухово: { lat: 55.8292, lon: 38.2736 },
  лобня: { lat: 56.0125, lon: 37.4753 },
  елабуга: { lat: 55.7583, lon: 52.0478 },
  ачинск: { lat: 56.2694, lon: 90.4994 },
  мытищи: { lat: 55.9116, lon: 37.7308 },
  химки: { lat: 55.8887, lon: 37.4304 },
  люберцы: { lat: 55.6772, lon: 37.8932 },
  балашиха: { lat: 55.7963, lon: 37.9381 },
  видное: { lat: 55.5511, lon: 37.7058 },
  домодедово: { lat: 55.4414, lon: 37.7554 },
  одинцово: { lat: 55.6789, lon: 37.2647 },
  красногорск: { lat: 55.8311, lon: 37.3294 },
  солнечногорск: { lat: 56.1833, lon: 36.9833 },
  клин: { lat: 56.3333, lon: 36.7333 },
  серпухов: { lat: 54.9167, lon: 37.4167 },
  раменское: { lat: 55.5786, lon: 38.2289 },
  пушкино: { lat: 56.0117, lon: 37.8489 },
  'сергиев посад': { lat: 56.3153, lon: 38.1361 },
  дмитров: { lat: 56.3444, lon: 37.5208 },
  долгопрудный: { lat: 55.9333, lon: 37.5 },
  реутов: { lat: 55.7606, lon: 37.8617 },
  королев: { lat: 55.9142, lon: 37.8258 },
  щелково: { lat: 55.9222, lon: 37.9981 },
  жуковский: { lat: 55.5975, lon: 38.1189 },
  чехов: { lat: 55.1481, lon: 37.4722 },
  нарофоминск: { lat: 55.3889, lon: 36.7333 },
  дубна: { lat: 56.7333, lon: 37.1667 },
  кстово: { lat: 56.15, lon: 44.2 },
  арзамас: { lat: 55.3949, lon: 43.8399 },
  бор: { lat: 56.3578, lon: 44.0675 },
  саров: { lat: 54.9356, lon: 43.3236 },
};

const CITY_ID_COORDINATES: Record<number, { lat: number; lon: number }> = {
  3611: { lat: 55.7558, lon: 37.6173 }, // Москва
  1: { lat: 59.9343, lon: 30.3351 },    // Санкт-Петербург
  60: { lat: 56.8389, lon: 60.6057 },   // Екатеринбург
  80: { lat: 55.7887, lon: 49.1221 },   // Казань
  135: { lat: 56.3269, lon: 44.0059 },  // Нижний Новгород
  170: { lat: 55.0084, lon: 82.9357 },  // Новосибирск
  284: { lat: 55.7236, lon: 84.8861 },  // Юрга
  1440: { lat: 55.7436, lon: 52.4089 }, // Набережные Челны
  1257: { lat: 55.4312, lon: 37.5458 }, // Подольск
  1268: { lat: 55.8553, lon: 38.4419 }, // Ногинск
  9632: { lat: 55.8292, lon: 38.2736 }, // Обухово
  1254: { lat: 56.0125, lon: 37.4753 }, // Лобня
  7: { lat: 56.2694, lon: 90.4994 },    // Ачинск
  2145: { lat: 43.9056, lon: 42.7169 }, // Кисловодск
  47: { lat: 51.6608, lon: 39.2003 },   // Воронеж
  160: { lat: 54.9885, lon: 73.3242 },  // Омск
  55: { lat: 56.129, lon: 40.4066 },    // Владимир
  105: { lat: 56.0153, lon: 92.8932 },  // Красноярск
  230: { lat: 56.4977, lon: 84.9744 },  // Томск
  180: { lat: 58.0105, lon: 56.2502 },  // Пермь
  90: { lat: 52.2871, lon: 104.305 },   // Иркутск
};

function resolveCityCoords(rawName?: string): { lat: number; lon: number } | null {
  if (!rawName) return null;
  const trimmed = rawName.trim();
  if (trimmed.startsWith('Город #') || trimmed.startsWith('город #')) {
    const id = parseInt(trimmed.replace(/\D/g, ''), 10);
    if (!isNaN(id) && CITY_ID_COORDINATES[id]) {
      return CITY_ID_COORDINATES[id];
    }
  }

  let clean = trimmed.split(',')[0].split('(')[0].trim().toLowerCase();
  clean = clean.replace(/^(г\.|г\s|город\s|с\.|село\s|п\.|пос\.|поселок\s|д\.|деревня\s|рп\.\s|рп\s|ст-ца\s)/i, '').trim();
  clean = clean.replace(/(\sг\.|\sг|\sп\.|\sс\.)$/i, '').trim();
  clean = clean.replace(/ё/g, 'е');
  if (HUB_COORDINATES[clean]) {
    return HUB_COORDINATES[clean];
  }
  for (const [key, coords] of Object.entries(HUB_COORDINATES)) {
    if (clean === key || clean.startsWith(key) || key.startsWith(clean) || clean.includes(key)) {
      return coords;
    }
  }
  return null;
}

export const MiniMap: React.FC<MiniMapProps> = ({
  fromCity = '',
  toCity = '',
  fromLat,
  fromLon,
  toLat,
  toLon,
  distanceKm = 0,
  travelTime = '',
  className = '',
  compact = false,
}) => {
  const [mapType, setMapType] = useState<'map' | 'sat' | 'skl'>('map');
  const [imgError, setImgError] = useState(false);

  const resolvedFrom =
    fromLat && fromLon && fromLat !== 0 && fromLon !== 0
      ? { lat: fromLat, lon: fromLon }
      : resolveCityCoords(fromCity);
  const resolvedTo =
    toLat && toLon && toLat !== 0 && toLon !== 0
      ? { lat: toLat, lon: toLon }
      : resolveCityCoords(toCity);

  const hasCoords = Boolean(resolvedFrom && resolvedTo);

  // Ультрачеткая статическая карта Яндекс (разрешение 650x365 с коэффициентом scale=2.0 дает 1300x730 Retina HD)
  const mapUrl = hasCoords && resolvedFrom && resolvedTo
    ? `https://static-maps.yandex.ru/1.x/?l=${mapType === 'skl' ? 'sat,skl' : mapType}&size=650,365&scale=2.0&pt=${resolvedFrom.lon},${resolvedFrom.lat},pm2gnm~${resolvedTo.lon},${resolvedTo.lat},pm2rdm&pl=c:d97706ff,w:5,${resolvedFrom.lon},${resolvedFrom.lat},${resolvedTo.lon},${resolvedTo.lat}`
    : '';

  // Ссылка для открытия интерактивного маршрута в Яндекс.Картах
  const yandexRouteUrl = hasCoords && resolvedFrom && resolvedTo
    ? `https://yandex.ru/maps/?rtext=${resolvedFrom.lat},${resolvedFrom.lon}~${resolvedTo.lat},${resolvedTo.lon}&rtt=auto`
    : `https://yandex.ru/maps/?rtext=${encodeURIComponent(fromCity || 'Москва')}~${encodeURIComponent(toCity || 'Санкт-Петербург')}&rtt=auto`;

  // Расчет телеметрии рейса (20-тонная еврофура: 33 л / 100 км, ДТ 75 ₽, Платон 3.05 ₽/км)
  const fuelLiters = distanceKm > 0 ? Math.round(distanceKm * 0.33) : 0;
  const fuelCostRub = distanceKm > 0 ? Math.round(fuelLiters * 75) : 0;
  const platonCostRub = distanceKm > 0 ? Math.round(distanceKm * 3.05) : 0;

  // Оценка времени в пути (средняя скорость 65 км/ч с учетом пауз режима РТО)
  const hoursDriving = distanceKm > 0 ? distanceKm / 65 : 0;
  const restCycles = Math.floor(hoursDriving / 9);
  const totalHours = Math.round((hoursDriving + restCycles * 11) * 10) / 10;
  const days = Math.floor(totalHours / 24);
  const remHours = Math.floor(totalHours % 24);
  const calculatedTravelTime =
    days > 0 ? `${days} дн ${remHours} ч` : `${Math.max(1, Math.round(totalHours))} ч`;
  const displayTravelTime = travelTime || calculatedTravelTime;

  if (compact) {
    return (
      <a
        href={yandexRouteUrl}
        target="_blank"
        rel="noopener noreferrer"
        title="Открыть автомаршрут на Яндекс.Картах"
        className={`inline-flex items-center gap-1.5 px-2 py-1 rounded bg-[#F4F5F6] dark:bg-[#16181B] hover:bg-[#E5E7EB] dark:hover:bg-[#2E333D] text-[11px] font-mono text-[#D97706] dark:text-[#F59E0B] transition-colors border border-[#CBD0D8]/60 dark:border-[#3F4552]/60 ${className}`}
      >
        <Navigation className="w-3 h-3 text-[#D97706] dark:text-[#F59E0B]" />
        <span>{distanceKm > 0 ? `${Math.round(distanceKm)} км` : 'Карта'}</span>
        <ExternalLink className="w-2.5 h-2.5 opacity-60" />
      </a>
    );
  }

  return (
    <div
      className={`relative group rounded-lg overflow-hidden border border-[#E5E7EB] dark:border-[#2E333D] bg-[#FAFBFB] dark:bg-[#1C1F24] select-none ${className}`}
    >
      <a
        href={yandexRouteUrl}
        target="_blank"
        rel="noopener noreferrer"
        className="block relative aspect-video w-full overflow-hidden cursor-pointer"
        title="Нажмите, чтобы открыть маршрут на Яндекс.Картах"
      >
        {hasCoords && !imgError ? (
          <img
            src={mapUrl}
            alt={`Маршрут ${fromCity} — ${toCity}`}
            className="w-full h-full object-cover transition-transform duration-300 group-hover:scale-105"
            loading="lazy"
            onError={() => setImgError(true)}
          />
        ) : (
          <iframe
            src={`https://yandex.ru/map-widget/v1/?rtext=${encodeURIComponent(fromCity.split(',')[0].trim())}~${encodeURIComponent(toCity.split(',')[0].trim())}&rtt=auto`}
            title={`Маршрут ${fromCity} — ${toCity}`}
            className="w-full h-full border-0"
            loading="lazy"
          />
        )}

        {/* Километраж и плашка маршрута поверх карты */}
        <div className="absolute top-2 left-2 px-2 py-0.5 rounded bg-black/75 backdrop-blur-xs text-white text-[10px] font-medium flex items-center gap-1 shadow-xs pointer-events-none z-10">
          <Navigation className="w-2.5 h-2.5 text-amber-400" />
          <span>
            {fromCity} ➔ {toCity}
          </span>
        </div>

        {/* Переключатель слоев: Схема / Спутник / Гибрид */}
        {hasCoords && !imgError && (
          <div className="absolute top-2 right-2 z-20 flex items-center bg-black/75 backdrop-blur-xs rounded p-0.5 border border-white/20 text-[10px]">
            <button
              type="button"
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                setMapType('map');
              }}
              className={`px-1.5 py-0.5 rounded transition-colors ${mapType === 'map' ? 'bg-[#D97706] text-white font-bold' : 'text-zinc-300 hover:text-white'}`}
              title="Обычная векторная схема"
            >
              Схема
            </button>
            <button
              type="button"
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                setMapType('sat');
              }}
              className={`px-1.5 py-0.5 rounded transition-colors ${mapType === 'sat' ? 'bg-[#D97706] text-white font-bold' : 'text-zinc-300 hover:text-white'}`}
              title="Спутниковая съемка"
            >
              Спутник
            </button>
            <button
              type="button"
              onClick={(e) => {
                e.preventDefault();
                e.stopPropagation();
                setMapType('skl');
              }}
              className={`px-1.5 py-0.5 rounded transition-colors ${mapType === 'skl' ? 'bg-[#D97706] text-white font-bold' : 'text-zinc-300 hover:text-white'}`}
              title="Спутник с подписями дорог"
            >
              Гибрид
            </button>
          </div>
        )}

        {distanceKm > 0 && (
          <div className="absolute bottom-2 right-2 px-2 py-0.5 rounded bg-[#16181B]/90 backdrop-blur-xs text-white text-[11px] font-mono font-bold flex items-center gap-1 shadow-xs pointer-events-none z-10">
            <Navigation className="w-3 h-3 text-amber-400" />
            <span>{Math.round(distanceKm).toLocaleString()} км</span>
          </div>
        )}

        {/* Индикатор кликабельности */}
        <div className="absolute inset-0 bg-amber-500/0 group-hover:bg-amber-500/10 transition-colors pointer-events-none flex items-center justify-center opacity-0 group-hover:opacity-100">
          <span className="px-2.5 py-1 rounded-full bg-white/90 dark:bg-black/90 text-[#D97706] dark:text-[#F59E0B] text-xs font-semibold shadow-md flex items-center gap-1 backdrop-blur-xs">
            Яндекс.Карты <ExternalLink className="w-3 h-3" />
          </span>
        </div>
      </a>

      {/* Быстрая плашка телеметрии рейса внизу карточки карты */}
      {distanceKm > 0 && (
        <div className="p-2 border-t border-[#E5E7EB] dark:border-[#2E333D] bg-white/80 dark:bg-[#1C1F24]/80 text-[11px] grid grid-cols-3 gap-1">
          <div className="flex items-center gap-1 text-[#475569] dark:text-[#94A3B8]" title="Ориентировочное время в пути">
            <Clock className="w-3 h-3 text-[#D97706]" />
            <span className="truncate">{displayTravelTime}</span>
          </div>
          <div className="flex items-center gap-1 text-[#475569] dark:text-[#94A3B8]" title={`Расход ДТ: ${fuelLiters} л (~${fuelCostRub.toLocaleString()} ₽)`}>
            <Fuel className="w-3 h-3 text-emerald-500" />
            <span className="truncate">~{fuelCostRub.toLocaleString()} ₽</span>
          </div>
          <div className="flex items-center gap-1 text-[#5A606D] dark:text-[#9DA4B0]" title={`Платон (3.05 ₽/км): ~${platonCostRub.toLocaleString()} ₽`}>
            <ShieldAlert className="w-3 h-3 text-amber-500" />
            <span className="truncate">Плат: ~{platonCostRub.toLocaleString()} ₽</span>
          </div>
        </div>
      )}
    </div>
  );
};
