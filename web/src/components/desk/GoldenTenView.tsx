import React, { useState, useEffect, useCallback } from 'react';
import {
  Flame,
  Star,
  Zap,
  TrendingUp,
  RefreshCw,
  Copy,
  Check,
  Search,
  ArrowRight,
  ShieldAlert,
} from 'lucide-react';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { Badge } from '../ui/Badge';
import { api } from '../../lib/api';

export interface GoldenTenCargo {
  score: number;
  category: string;
  firm_name: string;
  ati_id: string;
  load_num: string;
  load_id: string;
  route: string;
  city_from: string;
  city_to: string;
  dist_km: number;
  donor_price: number;
  donor_nds: number;
  donor_nonds: number;
  donor_rub_km: number;
  driver_rate: number;
  margin_rub: number;
  driver_rub_km: number;
  weight_ton: number;
  volume_m3: number;
  cargo_type: string;
  truck_type: string;
  first_date: string;
}

export interface GoldenTenViewProps {
  onCloneLoad?: (cargo: any) => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

interface GoldenTenCache {
  loads: GoldenTenCargo[];
  mode: 'siberia' | 'moscow' | 'all';
  fromCity: string;
  fromRadius: number;
  toCity: string;
  toRadius: number;
  minWeight: string;
  maxWeight: string;
  minVolume: string;
  maxVolume: string;
  truckType: string;
  paymentType: string;
  sortBy: 'margin' | 'rate' | 'rub_km' | 'score';
  minRubKm: string;
}

const CACHE_STORAGE_KEY = 'doclogista_golden_ten_cache';

const loadCacheFromStorage = (): GoldenTenCache | null => {
  try {
    const raw = sessionStorage.getItem(CACHE_STORAGE_KEY);
    if (!raw) return null;
    return JSON.parse(raw) as GoldenTenCache;
  } catch {
    return null;
  }
};

const saveCacheToStorage = (cache: GoldenTenCache) => {
  try {
    sessionStorage.setItem(CACHE_STORAGE_KEY, JSON.stringify(cache));
  } catch {
    // ignore
  }
};

let memoryCache: GoldenTenCache | null = loadCacheFromStorage();

export const GoldenTenView: React.FC<GoldenTenViewProps> = ({ onCloneLoad, onNotify }) => {
  const [mode, setMode] = useState<'siberia' | 'moscow' | 'all'>(memoryCache?.mode || 'all');
  const [fromCity, setFromCity] = useState<string>(memoryCache?.fromCity || '');
  const [fromRadius, setFromRadius] = useState<number>(memoryCache?.fromRadius ?? 0);
  const [toCity, setToCity] = useState<string>(memoryCache?.toCity || '');
  const [toRadius, setToRadius] = useState<number>(memoryCache?.toRadius ?? 0);
  const [minWeight, setMinWeight] = useState<string>(memoryCache?.minWeight || '');
  const [maxWeight, setMaxWeight] = useState<string>(memoryCache?.maxWeight || '');
  const [minVolume, setMinVolume] = useState<string>(memoryCache?.minVolume || '');
  const [maxVolume, setMaxVolume] = useState<string>(memoryCache?.maxVolume || '');
  const [truckType, setTruckType] = useState<string>(memoryCache?.truckType || 'all');
  const [paymentType, setPaymentType] = useState<string>(memoryCache?.paymentType || 'all');
  const [sortBy, setSortBy] = useState<'margin' | 'rate' | 'rub_km' | 'score'>(memoryCache?.sortBy || 'margin');
  const [minRubKm, setMinRubKm] = useState<string>(memoryCache?.minRubKm || '40');

  const [loads, setLoads] = useState<GoldenTenCargo[]>(memoryCache?.loads || []);
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const fetchGoldenTen = useCallback(async () => {
    setIsLoading(true);
    try {
      const minW = minWeight.trim() ? parseFloat(minWeight) : undefined;
      const maxW = maxWeight.trim() ? parseFloat(maxWeight) : undefined;
      const minRkm = minRubKm.trim() ? parseFloat(minRubKm) : undefined;

      const res = await api.getGoldenTenLoads({
        mode,
        from: fromCity.trim() || undefined,
        radius_from: fromRadius > 0 ? fromRadius : undefined,
        to: toCity.trim() || undefined,
        radius_to: toRadius > 0 ? toRadius : undefined,
        min_weight: minW && !isNaN(minW) ? minW : undefined,
        max_weight: maxW && !isNaN(maxW) ? maxW : undefined,
        truck_type: truckType !== 'all' ? truckType : undefined,
        payment_type: paymentType !== 'all' ? paymentType : undefined,
        sort_by: sortBy,
        min_rub_km: minRkm && !isNaN(minRkm) ? minRkm : undefined,
        top: 10,
      });
      if (res.success) {
        const newLoads = res.loads || [];
        setLoads(newLoads);
        const newCache: GoldenTenCache = {
          loads: newLoads,
          mode,
          fromCity,
          fromRadius,
          toCity,
          toRadius,
          minWeight,
          maxWeight,
          minVolume,
          maxVolume,
          truckType,
          paymentType,
          sortBy,
          minRubKm,
        };
        memoryCache = newCache;
        saveCacheToStorage(newCache);
      }
    } catch (err: any) {
      console.error('Fetch golden ten error:', err);
      onNotify?.('error', err.message || 'Ошибка загрузки Золотой десятки');
    } finally {
      setIsLoading(false);
    }
  }, [mode, fromCity, fromRadius, toCity, toRadius, minWeight, maxWeight, truckType, paymentType, sortBy, minRubKm, onNotify]);

  useEffect(() => {
    // Загружаем только если нет закэшированных данных
    if (!memoryCache || memoryCache.loads.length === 0) {
      void fetchGoldenTen();
    }
  }, []);

  const handleResetFilters = () => {
    setMode('all');
    setFromCity('');
    setFromRadius(0);
    setToCity('');
    setToRadius(0);
    setMinWeight('');
    setMaxWeight('');
    setMinVolume('');
    setMaxVolume('');
    setTruckType('all');
    setPaymentType('all');
    setSortBy('margin');
    setMinRubKm('40');
    sessionStorage.removeItem(CACHE_STORAGE_KEY);
    memoryCache = null;
  };

  const handleCopyOffer = (cargo: GoldenTenCargo) => {
    const text = `Груз: ${cargo.route}\nТранспорт: ${cargo.truck_type}, ${cargo.weight_ton}т / ${cargo.volume_m3}м³\nХарактер: ${cargo.cargo_type}\nСтавка водителю: ${cargo.driver_rate.toLocaleString('ru-RU')} ₽ (${cargo.driver_rub_km} ₽/км)\nДата: ${cargo.first_date || 'на днях'}`;
    void navigator.clipboard.writeText(text);
    setCopiedKey(cargo.load_id);
    onNotify?.('success', 'Оффер водителю скопирован в буфер обмена');
    setTimeout(() => setCopiedKey(null), 1800);
  };

  const handleCloneClick = (cargo: GoldenTenCargo) => {
    if (onCloneLoad) {
      onCloneLoad({
        Id: cargo.load_id,
        LoadNumber: cargo.load_num,
        Loading: { City: cargo.city_from, FirstDate: cargo.first_date },
        Unloading: { City: cargo.city_to },
        Distance: cargo.dist_km,
        Cargo: { Weight: cargo.weight_ton, Volume: cargo.volume_m3, CargoType: cargo.cargo_type },
        Payment: { RateSum: cargo.donor_price, RecommendedDriverRate: cargo.driver_rate, Margin: cargo.margin_rub },
        DonorFirm: { AtiId: cargo.ati_id, Name: cargo.firm_name },
      });
    } else {
      onNotify?.('info', `Заявка ${cargo.load_num} готова к клонированию со ставкой ${cargo.driver_rate.toLocaleString('ru-RU')} ₽`);
    }
  };

  return (
    <div className="flex-1 flex flex-col h-full bg-[#F4F5F6] dark:bg-[#16181B] overflow-hidden">
      {/* 1. ШАПКА МОДУЛЯ */}
      <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border-b border-[#E5E7EB] dark:border-[#2E333D] px-6 py-3 space-y-2.5 shrink-0">
        <div className="flex items-center justify-between gap-4">
          <div className="flex items-center gap-2">
            <h1 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF] uppercase tracking-wide">
              Золотая десятка
            </h1>
            <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
              Топ маржинальных маршрутов
            </span>
          </div>

          <div className="flex items-center gap-2">
            <Button
              variant="outline"
              size="sm"
              onClick={handleResetFilters}
              className="text-xs h-7 border-[#E5E7EB] dark:border-[#2E333D]"
            >
              Сброс
            </Button>
            <Button
              variant="primary"
              size="sm"
              onClick={fetchGoldenTen}
              disabled={isLoading}
              className="text-xs gap-1.5 h-7"
            >
              <RefreshCw className={`w-3.5 h-3.5 ${isLoading ? 'animate-spin' : ''}`} />
              Найти 10 лучших
            </Button>
          </div>
        </div>

        {/* 2. ПАНЕЛЬ ПОИСКА: МАРШРУТ И РАДИУСЫ */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-3 pt-1">
          {/* Пункт погрузки (Откуда) + Радиус */}
          <div className="flex items-center gap-1.5">
            <div className="relative flex-1">
              <Search className="w-3.5 h-3.5 text-[#94A3B8] absolute left-2.5 top-2" />
              <Input
                value={fromCity}
                onChange={(e) => setFromCity(e.target.value)}
                placeholder="Откуда (город)..."
                className="h-7 pl-8 text-xs bg-white dark:bg-[#16181B] border-[#E5E7EB] dark:border-[#2E333D]"
              />
            </div>
            <select
              value={fromRadius}
              onChange={(e) => setFromRadius(Number(e.target.value))}
              className="h-7 px-2 rounded-lg bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] text-xs border border-[#E5E7EB] dark:border-[#2E333D] cursor-pointer"
              title="Радиус вокруг пункта погрузки"
            >
              <option value={0}>Точный город</option>
              <option value={50}>+ 50 км</option>
              <option value={100}>+ 100 км</option>
              <option value={200}>+ 200 км</option>
              <option value={300}>+ 300 км</option>
              <option value={500}>+ 500 км</option>
            </select>
          </div>

          {/* Пункт выгрузки (Куда) + Радиус */}
          <div className="flex items-center gap-1.5">
            <div className="relative flex-1">
              <Search className="w-3.5 h-3.5 text-[#94A3B8] absolute left-2.5 top-2" />
              <Input
                value={toCity}
                onChange={(e) => setToCity(e.target.value)}
                placeholder="Куда (город)..."
                className="h-7 pl-8 text-xs bg-white dark:bg-[#16181B] border-[#E5E7EB] dark:border-[#2E333D]"
              />
            </div>
            <select
              value={toRadius}
              onChange={(e) => setToRadius(Number(e.target.value))}
              className="h-7 px-2 rounded-lg bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] text-xs border border-[#E5E7EB] dark:border-[#2E333D] cursor-pointer"
              title="Радиус вокруг пункта выгрузки"
            >
              <option value={0}>Точный город</option>
              <option value={50}>+ 50 км</option>
              <option value={100}>+ 100 км</option>
              <option value={200}>+ 200 км</option>
              <option value={300}>+ 300 км</option>
              <option value={500}>+ 500 км</option>
            </select>
          </div>
        </div>

        {/* 3. ВТОРАЯ СТРОКА ФИЛЬТРОВ: ТОЧНЫЕ ЧИСЛОВЫЕ ЗНАЧЕНИЯ */}
        <div className="flex flex-wrap items-center justify-between gap-2.5 pt-1 text-xs">
          {/* Вес: от - до */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Вес (т):</span>
            <input
              type="number"
              value={minWeight}
              onChange={(e) => setMinWeight(e.target.value)}
              placeholder="от"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <span>—</span>
            <input
              type="number"
              value={maxWeight}
              onChange={(e) => setMaxWeight(e.target.value)}
              placeholder="до"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>

          {/* Объем: от - до */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Объём (м³):</span>
            <input
              type="number"
              value={minVolume}
              onChange={(e) => setMinVolume(e.target.value)}
              placeholder="от"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <span>—</span>
            <input
              type="number"
              value={maxVolume}
              onChange={(e) => setMaxVolume(e.target.value)}
              placeholder="до"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>

          {/* Тариф от ₽/км (числовое поле, без ползунка) */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Ставка от (₽/км):</span>
            <input
              type="number"
              value={minRubKm}
              onChange={(e) => setMinRubKm(e.target.value)}
              placeholder="40"
              className="w-16 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>

          {/* Тип кузова */}
          <div className="flex items-center gap-1.5">
            <span className="text-[#64748B] dark:text-[#94A3B8]">Кузов:</span>
            <select
              value={truckType}
              onChange={(e) => setTruckType(e.target.value)}
              className="h-7 px-2 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] text-xs border border-[#E5E7EB] dark:border-[#2E333D] cursor-pointer"
            >
              <option value="all">Любой кузов</option>
              <option value="тент">Тент</option>
              <option value="реф">Рефрижератор</option>
              <option value="изотерм">Изотерм</option>
              <option value="борт">Бортовой</option>
            </select>
          </div>

          {/* Форма оплаты */}
          <div className="flex items-center gap-1.5">
            <span className="text-[#64748B] dark:text-[#94A3B8]">Оплата:</span>
            <select
              value={paymentType}
              onChange={(e) => setPaymentType(e.target.value)}
              className="h-7 px-2 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] text-xs border border-[#E5E7EB] dark:border-[#2E333D] cursor-pointer"
            >
              <option value="all">Любая</option>
              <option value="nds">С НДС</option>
              <option value="nonds">Без НДС</option>
            </select>
          </div>

          {/* Сортировка */}
          <div className="flex items-center gap-1.5">
            <span className="text-[#64748B] dark:text-[#94A3B8]">Сортировка:</span>
            <select
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value as any)}
              className="h-7 px-2 rounded bg-white dark:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF] text-xs border border-[#E5E7EB] dark:border-[#2E333D] cursor-pointer font-medium"
            >
              <option value="margin">По марже (₽)</option>
              <option value="rub_km">По тарифу (₽/км)</option>
              <option value="rate">По ставке заказчика</option>
              <option value="score">По общему скорингу</option>
            </select>
          </div>
        </div>
      </div>

      {/* 4. СПИСОК «ЗОЛОТОЙ ДЕСЯТКИ» */}
      <div className="flex-1 overflow-auto p-6 space-y-3">
        {isLoading ? (
          <div className="flex flex-col items-center justify-center py-20 text-[#94A3B8] gap-3">
            <RefreshCw className="w-8 h-8 animate-spin text-amber-500" />
            <p className="text-sm font-medium">Интеллектуальный скоринг 10 лучших маршрутов...</p>
          </div>
        ) : loads.length === 0 ? (
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-dashed border-[#E5E7EB] dark:border-[#2E333D] p-12 flex flex-col items-center text-center">
            <div className="w-12 h-12 rounded-xl bg-amber-500/10 dark:bg-amber-500/20 text-amber-500 flex items-center justify-center mb-4">
              <ShieldAlert className="w-6 h-6" />
            </div>
            <h3 className="text-base font-bold text-[#181A1F] dark:text-[#EAECEF] mb-1">
              Нет заявок по заданным параметрам маршрута
            </h3>
            <p className="text-xs text-[#6B7280] dark:text-[#9CA3AF] max-w-md mb-4">
              Попробуйте увеличить радиус поиска (+100..300 км), выбрать любой вес или снизить минимальный порог тарифа.
            </p>
            <Button
              variant="outline"
              size="sm"
              onClick={handleResetFilters}
              className="text-xs gap-1.5"
            >
              <RefreshCw className="w-3.5 h-3.5 text-amber-500" />
              Сбросить фильтры
            </Button>
          </div>
        ) : (
          loads.map((cargo, index) => (
            <div
              key={cargo.load_id || index}
              className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] shadow-xs hover:border-amber-400 dark:hover:border-amber-500/50 transition-all p-4 flex flex-col lg:flex-row lg:items-center justify-between gap-4"
            >
              {/* Левая колонка: Ранг, Маршрут, Параметры */}
              <div className="flex items-start gap-3.5 flex-1 min-w-0">
                <div className="w-9 h-9 rounded-xl bg-amber-500/15 text-amber-600 dark:text-amber-400 font-extrabold text-base flex items-center justify-center shrink-0 border border-amber-500/30">
                  #{index + 1}
                </div>
                <div className="space-y-1.5 min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <h3 className="text-base font-bold text-[#181A1F] dark:text-[#EAECEF] flex items-center gap-1.5">
                      <span>{cargo.city_from}</span>
                      <ArrowRight className="w-4 h-4 text-[#94A3B8]" />
                      <span>{cargo.city_to}</span>
                    </h3>
                    <Badge variant="amber" className="text-xs gap-1 font-semibold">
                      {cargo.category.includes('Сибирь') ? (
                        <Flame className="w-3.5 h-3.5 text-amber-500 inline" />
                      ) : cargo.category.includes('МО') ? (
                        <Star className="w-3.5 h-3.5 text-amber-500 inline" />
                      ) : cargo.category.includes('Высокий') ? (
                        <Zap className="w-3.5 h-3.5 text-amber-500 inline" />
                      ) : (
                        <TrendingUp className="w-3.5 h-3.5 text-amber-500 inline" />
                      )}
                      <span>{cargo.category}</span>
                    </Badge>
                    <span className="text-xs font-mono font-bold text-[#64748B] dark:text-[#94A3B8]">
                      {cargo.dist_km} км
                    </span>
                  </div>

                  <div className="text-xs text-[#64748B] dark:text-[#94A3B8] flex flex-wrap items-center gap-x-4 gap-y-1">
                    <span>Заказчик: <b className="text-[#181A1F] dark:text-[#EAECEF]">{cargo.firm_name}</b> (Код ATI {cargo.ati_id})</span>
                    <span>Груз: <b className="text-[#181A1F] dark:text-[#EAECEF]">{cargo.weight_ton}т / {cargo.volume_m3}м³</b> ({cargo.truck_type})</span>
                    {cargo.first_date && <span>Погрузка: <b className="text-[#181A1F] dark:text-[#EAECEF]">{cargo.first_date}</b></span>}
                  </div>
                </div>
              </div>

              {/* Правая колонка: КРУПНЫЙ ФИНАНСОВЫЙ БАР АРБИТРАЖА */}
              <div className="flex items-center gap-4 shrink-0 justify-between lg:justify-end border-t lg:border-t-0 pt-3 lg:pt-0 border-[#E5E7EB] dark:border-[#2E333D]">
                <div className="flex items-center gap-3">
                  {/* Ставка заказчика крупняком */}
                  <div className="text-right">
                    <span className="text-[10px] text-[#64748B] dark:text-[#94A3B8] uppercase tracking-wider block font-medium">
                      Заказчик
                    </span>
                    <span className="text-base font-extrabold font-mono text-[#0F172A] dark:text-[#F8FAFC]">
                      {cargo.donor_price.toLocaleString('ru-RU')} ₽
                    </span>
                    <span className="text-[10px] text-[#88909E] block">
                      ~{cargo.donor_rub_km} ₽/км
                    </span>
                  </div>

                  <span className="text-[#CBD5E1] dark:text-[#3F4552] text-lg font-light">➔</span>

                  {/* Наша ставка водителю крупняком */}
                  <div className="text-right">
                    <span className="text-[10px] text-[#64748B] dark:text-[#94A3B8] uppercase tracking-wider block font-medium">
                      Водителю
                    </span>
                    <span className="text-base font-extrabold font-mono text-amber-600 dark:text-amber-400">
                      {cargo.driver_rate.toLocaleString('ru-RU')} ₽
                    </span>
                    <span className="text-[10px] text-[#88909E] block">
                      ~{cargo.driver_rub_km} ₽/км
                    </span>
                  </div>

                  {/* Чистая маржа крупняком в зеленом бейдже */}
                  <div className="px-3 py-1.5 rounded-lg bg-emerald-50 dark:bg-emerald-950/40 border border-emerald-500/30 text-right shadow-2xs">
                    <span className="text-[10px] text-emerald-700 dark:text-emerald-400 uppercase tracking-wider block font-bold">
                      Чистая маржа
                    </span>
                    <span className="text-base font-black font-mono text-emerald-600 dark:text-emerald-400 flex items-center justify-end gap-1">
                      +{cargo.margin_rub.toLocaleString('ru-RU')} ₽
                    </span>
                  </div>
                </div>

                {/* Кнопки действий */}
                <div className="flex items-center gap-1.5 ml-2">
                  <Button
                    variant="outline"
                    size="sm"
                    onClick={() => handleCopyOffer(cargo)}
                    title="Скопировать оффер для водителя"
                    className="h-8 px-2.5 text-xs gap-1"
                  >
                    {copiedKey === cargo.load_id ? (
                      <Check className="w-3.5 h-3.5 text-emerald-600" />
                    ) : (
                      <Copy className="w-3.5 h-3.5 text-[#64748B]" />
                    )}
                    <span>{copiedKey === cargo.load_id ? 'Скопировано' : 'Оффер'}</span>
                  </Button>

                  <Button
                    variant="primary"
                    size="sm"
                    onClick={() => handleCloneClick(cargo)}
                    className="h-8 px-3 text-xs font-semibold"
                  >
                    Клонировать
                  </Button>
                </div>
              </div>
            </div>
          ))
        )}
      </div>
    </div>
  );
};
