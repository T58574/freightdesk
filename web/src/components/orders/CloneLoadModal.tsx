import React, { useState, useEffect, useMemo } from 'react';
import {
  X,
  Copy,
  Zap,
  ShieldCheck,
  Building,
  DollarSign,
  Check,
  Send,
  CheckCircle2,
  AlertTriangle,
  AlertCircle,
  Lock,
} from 'lucide-react';
import { api } from '../../lib/api';
import type { ATIOrder, CitySearchResult, StealthClonePayload } from '../../types';

interface CloneLoadModalProps {
  order: ATIOrder | null;
  isOpen: boolean;
  onClose: () => void;
  onSuccess: (clonedOrder: ATIOrder, marginRub: number, marginPct: number) => void;
  onNotify?: (type: 'success' | 'error' | 'info' | 'warning', title: string, message: string) => void;
}

const TRUCK_TYPES = [
  { id: 1, label: 'Тент' },
  { id: 4, label: 'Рефрижератор' },
  { id: 8, label: 'Изотерм' },
  { id: 16, label: 'Фургон' },
  { id: 64, label: 'Цельнометалл' },
  { id: 128, label: 'Бортовой' },
  { id: 2, label: 'Контейнер' },
  { id: 4096, label: 'Самосвал' },
  { id: 8192, label: 'Шаланда' },
  { id: 536870912, label: 'Трал' },
];

export const CloneLoadModal: React.FC<CloneLoadModalProps> = ({
  order,
  isOpen,
  onClose,
  onSuccess,
  onNotify,
}) => {
  if (!isOpen || !order) return null;

  // Базовые ставки донора
  const donorRate = order.rate_nds || order.rate_nonds || 100000;
  const donorRateNoNds = order.rate_nonds || Math.round(donorRate * 0.833);

  // Извлечение информации о доноре
  const donorContacts = useMemo(() => {
    let name = '';
    let phone = '';
    let email = '';
    let atiId = '';
    try {
      if (order.shipper_info?.startsWith('{')) {
        const parsed = JSON.parse(order.shipper_info);
        name = parsed.firm_name || parsed.shipper_name || parsed.contact_name || '';
        phone = parsed.phone || '';
        email = parsed.email || '';
        atiId = parsed.ati_id || '';
      } else if (order.shipper_info) {
        name = order.shipper_info;
      }
    } catch {
      name = order.shipper_info || '';
    }
    return { name, phone, email, atiId };
  }, [order.shipper_info]);

  // Состояние формы
  const [ourRate, setOurRate] = useState<number>(() => {
    if (order.rate_nds && order.rate_nds > 0) {
      return Math.round((order.rate_nds * 0.87) / 100) * 100;
    }
    return Math.round((donorRate * 0.87) / 100) * 100;
  });

  const [cityFrom, setCityFrom] = useState(order.route_from || '');
  const [cityFromId, setCityFromId] = useState<number | undefined>(undefined);
  const [cityTo, setCityTo] = useState(order.route_to || '');
  const [cityToId, setCityToId] = useState<number | undefined>(undefined);
  const [streetFrom, setStreetFrom] = useState('');
  const [streetTo, setStreetTo] = useState('');

  // Даты
  const todayStr = new Date().toISOString().split('T')[0];
  const [firstDate, setFirstDate] = useState(todayStr);
  const [lastDate, setLastDate] = useState(todayStr);
  const [isReadyToday, setIsReadyToday] = useState(true);

  // Параметры груза
  const [cargoName, setCargoName] = useState(order.cargo_info?.split(',')[0] || 'ТНП');
  const [weightTon, setWeightTon] = useState<number>(20.0);
  const [volumeM3, setVolumeM3] = useState<number>(82.0);

  // Кузова и погрузка с автоматическим определением по данным груза
  const [selectedTruckBits, setSelectedTruckBits] = useState<number>(() => {
    const info = ((order.cargo_info || '') + ' ' + (order.shipper_info || '')).toLowerCase();
    if (info.includes('реф')) return 4;
    if (info.includes('изотерм')) return 8;
    if (info.includes('борт')) return 128;
    if (info.includes('фургон')) return 16;
    if (info.includes('цельном')) return 64;
    if (info.includes('самосвал')) return 4096;
    if (info.includes('шаланд')) return 8192;
    if (info.includes('трал')) return 536870912;
    if (info.includes('контейнер')) return 2;
    return 1; // Тент по умолчанию
  });
  const [loadTop, setLoadTop] = useState(true);
  const [loadSide, setLoadSide] = useState(true);
  const [loadBack, setLoadBack] = useState(true);

  const [unloadTop, setUnloadTop] = useState(true);
  const [unloadSide, setUnloadSide] = useState(true);
  const [unloadBack, setUnloadBack] = useState(true);

  // Дополнительные опции
  const [hasKoniki, setHasKoniki] = useState(false);
  const [hasTir, setHasTir] = useState(false);
  const [hasCmr, setHasCmr] = useState(false);
  const [hasStsepka, setHasStsepka] = useState(false);

  // Условия оплаты
  const [payDays, setPayDays] = useState(3);
  const [payDaysEnabled, setPayDaysEnabled] = useState(true);
  const [prepayPercent, setPrepayPercent] = useState(0);
  const [torgAllowed, setTorgAllowed] = useState(false);
  const [onUnloadPay, setOnUnloadPay] = useState(false);

  // Примечания и Стелс
  const [notes, setNotes] = useState('Тент 20т/82м3. Погрузка верх/бок/зад. Ремни.');
  const [internalComment, setInternalComment] = useState<string>(() => {
    const firm = donorContacts.name || 'Прямой заказчик';
    const tel = donorContacts.phone ? `Тел: ${donorContacts.phone}` : '';
    const num = order.order_number || order.ati_order_id ? `Груз #${order.order_number || order.ati_order_id}` : '';
    return [firm, tel, num].filter(Boolean).join(', ');
  });
  const [stealthEnabled, setStealthEnabled] = useState(true);
  const [isPublishing, setIsPublishing] = useState(false);

  // Автокомплит городов
  const [cityFromSuggestions, setCityFromSuggestions] = useState<CitySearchResult[]>([]);
  const [cityToSuggestions, setCityToSuggestions] = useState<CitySearchResult[]>([]);
  const [showFromSuggestions, setShowFromSuggestions] = useState(false);
  const [showToSuggestions, setShowToSuggestions] = useState(false);

  // Расчет маржи
  const marginRub = useMemo(() => donorRate - ourRate, [donorRate, ourRate]);
  const marginPct = useMemo(() => {
    if (donorRate <= 0) return 0;
    return Math.round((marginRub / donorRate) * 1000) / 10;
  }, [donorRate, marginRub]);

  // Поиск городов при вводе
  useEffect(() => {
    if (cityFrom.trim().length >= 2) {
      api.lookupCities(cityFrom.trim(), 5).then((res) => {
        if (res.success) setCityFromSuggestions(res.cities);
      }).catch(() => {});
    } else {
      setCityFromSuggestions([]);
    }
  }, [cityFrom]);

  useEffect(() => {
    if (cityTo.trim().length >= 2) {
      api.lookupCities(cityTo.trim(), 5).then((res) => {
        if (res.success) setCityToSuggestions(res.cities);
      }).catch(() => {});
    } else {
      setCityToSuggestions([]);
    }
  }, [cityTo]);

  // Быстрые формулы
  const handleApply13Nds = () => {
    const calc = Math.round((donorRate * 0.87) / 100) * 100;
    setOurRate(calc);
  };

  const handleApplyDonorNoNds = () => {
    setOurRate(donorRateNoNds);
  };

  const handleAdjustRate = (delta: number) => {
    setOurRate((prev) => Math.max(1000, prev + delta));
  };

  const handleTruckToggle = (bit: number) => {
    setSelectedTruckBits((prev) => (prev ^ bit) || bit);
  };

  // Публикация
  const handlePublish = async () => {
    if (!cityFrom.trim() || !cityTo.trim()) {
      onNotify?.('error', 'Ошибка', 'Укажите пункты погрузки и выгрузки');
      return;
    }

    if (ourRate <= 0) {
      onNotify?.('error', 'Ошибка', 'Укажите корректную ставку перевозчику');
      return;
    }

    setIsPublishing(true);

    try {
      const loadMask = (loadTop ? 1 : 0) | (loadSide ? 2 : 0) | (loadBack ? 4 : 0) || 7;
      const unloadMask = (unloadTop ? 1 : 0) | (unloadSide ? 2 : 0) | (unloadBack ? 4 : 0) || 7;

      const payload: StealthClonePayload = {
        donor_load_id: order.ati_order_id || order.id,
        donor_rate: donorRate,
        our_rate: ourRate,
        raw_notes: notes,
        route_from: cityFrom.trim(),
        route_to: cityTo.trim(),
        cargo_info: cargoName.trim(),
        donor_firm_name: donorContacts.name,
        donor_phone: donorContacts.phone,
        donor_email: donorContacts.email,
        donor_ati_id: donorContacts.atiId,
        internal_comment: internalComment.trim() || undefined,
        first_date: firstDate,
        last_date: lastDate,
        date_type: firstDate === lastDate ? (isReadyToday ? 0 : 0) : 1,
        ready: isReadyToday,
        stealth_list_id: stealthEnabled ? 'eb88eeab-5c5f-4ccd-a587-bd3b9f179058' : '',
        loading: {
          city_id: cityFromId,
          city: cityFrom.trim(),
          street: streetFrom.trim() || undefined,
          ready: isReadyToday,
        },
        unloading: {
          city_id: cityToId,
          city: cityTo.trim(),
          street: streetTo.trim() || undefined,
        },
        cargo: {
          cargo_type: cargoName.trim(),
          cargo_type_id: 46,
          weight: weightTon,
          volume: volumeM3,
          dogruz_type: 1,
        },
        transport: {
          car_type: selectedTruckBits,
          car_type_string: String(selectedTruckBits),
          loading_type: loadMask,
          loading_logical_operator: 'OR',
          loading_logical_operator_str: 'OR',
          unloading_type: unloadMask,
          unloading_logical_operator: 'OR',
          unloading_logical_operator_str: 'OR',
          trucks_quantity: 1,
          koniki: hasKoniki,
          stsepka: hasStsepka,
          tir: hasTir,
          cmr: hasCmr,
        },
        payment: {
          currency_id: 1,
          money_type: 1,
          sum_without_nds: ourRate,
          pay_days: payDays,
          pay_days_enabled: payDaysEnabled,
          fixed_rate: true,
          torg: torgAllowed,
          prepay_percent: prepayPercent,
          prepay_percent_enabled: prepayPercent > 0,
          on_unloading: onUnloadPay,
        },
      };

      const res = await api.stealthClone(payload);
      if (res.success) {
        onNotify?.(
          'success',
          'Заявка успешно опубликована!',
          `Стелс-груз №${res.cloned_load_id} размещен на ATI.SU (Маржа: ${marginRub.toLocaleString()} ₽ / +${marginPct}%)`
        );
        onSuccess(res.order, marginRub, marginPct);
        onClose();
      }
    } catch (err: any) {
      onNotify?.('error', 'Ошибка публикации на бирже ATI.SU', err.message || 'Не удалось разместить груз');
    } finally {
      setIsPublishing(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/60 backdrop-blur-xs animate-in fade-in duration-200">
      <div className="relative w-full max-w-2xl bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E5E7EB] dark:border-[#2E333D] rounded-xl shadow-2xl overflow-hidden flex flex-col max-h-[90vh] text-[#181A1F] dark:text-[#EAECEF]">
        {/* Заголовок */}
        <div className="px-5 py-4 border-b border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between bg-[#F4F5F6] dark:bg-[#16181B]">
          <div className="flex items-center gap-2.5">
            <div className="p-2 rounded-lg bg-amber-500/10 text-[#D97706] dark:text-[#F59E0B] border border-amber-500/20">
              <Copy className="w-5 h-5" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h3 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF]">
                  Стелс-клонирование заявки
                </h3>
                <span className="px-2 py-0.5 rounded text-[10px] font-mono font-medium bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20">
                  OpenAPI v1.0
                </span>
              </div>
              <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
                Донор #{order.ati_order_id || order.order_number} • Исходная ставка:{' '}
                <b>{donorRate.toLocaleString()} ₽</b>
              </p>
            </div>
          </div>
          <button
            onClick={onClose}
            className="p-1.5 rounded-lg text-[#88909E] hover:text-[#181A1F] dark:text-[#636B78] dark:hover:text-[#EAECEF] hover:bg-[#E5E7EB] dark:hover:bg-[#2E333D] transition-colors"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Тело модалки */}
        <div className="p-5 overflow-y-auto space-y-5 text-[13px]">
          {/* Секция 1: Маршрут и склады */}
          <div className="space-y-3">
            <div className="flex items-center gap-2 text-xs font-bold text-[#5A606D] dark:text-[#9DA4B0] uppercase tracking-wider">
              <Building className="w-4 h-4 text-[#D97706]" />
              <span>Маршрут и склады</span>
            </div>

            <div className="grid grid-cols-2 gap-3">
              {/* Откуда */}
              <div className="relative">
                <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                  Откуда (город):
                </label>
                <input
                  type="text"
                  value={cityFrom}
                  onChange={(e) => {
                    setCityFrom(e.target.value);
                    setShowFromSuggestions(true);
                  }}
                  onFocus={() => setShowFromSuggestions(true)}
                  placeholder="Напр. Казань"
                  className="w-full h-9 px-3 text-sm rounded-lg border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706] focus:ring-1 focus:ring-amber-500/20"
                />
                {showFromSuggestions && cityFromSuggestions.length > 0 && (
                  <div className="absolute left-0 right-0 top-full mt-1 z-30 bg-white dark:bg-[#1E232B] border border-[#CBD0D8] dark:border-[#3F4552] rounded-lg shadow-lg max-h-48 overflow-y-auto">
                    {cityFromSuggestions.map((c) => (
                      <button
                        key={c.city_id}
                        type="button"
                        onClick={() => {
                          setCityFrom(c.city_name);
                          setCityFromId(c.city_id);
                          setShowFromSuggestions(false);
                        }}
                        className="w-full text-left px-3 py-2 text-xs hover:bg-[#F1F5F9] dark:hover:bg-[#2B313C] flex items-center justify-between"
                      >
                        <span>{c.city_name}</span>
                        <span className="text-[10px] text-[#94A3B8]">ID: {c.city_id}</span>
                      </button>
                    ))}
                  </div>
                )}
                <input
                  type="text"
                  value={streetFrom}
                  onChange={(e) => setStreetFrom(e.target.value)}
                  placeholder="Склад погрузки (ул. Заводская 5)..."
                  className="w-full h-8 px-3 text-xs mt-1.5 rounded-md border border-[#CBD0D8]/70 dark:border-[#3F4552]/70 bg-[#FAFBFB] dark:bg-[#1A1E24] text-[#475569] dark:text-[#CBD5E1]"
                />
              </div>

              {/* Куда */}
              <div className="relative">
                <label className="block text-xs font-semibold text-[#475569] dark:text-[#94A3B8] mb-1">
                  Куда (город):
                </label>
                <input
                  type="text"
                  value={cityTo}
                  onChange={(e) => {
                    setCityTo(e.target.value);
                    setCityToId(undefined);
                    setShowToSuggestions(true);
                  }}
                  onFocus={() => setShowToSuggestions(true)}
                  placeholder="Напр. Екатеринбург"
                  className="w-full h-9 px-3 text-sm rounded-lg border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706] focus:ring-1 focus:ring-amber-500/20"
                />
                {showToSuggestions && cityToSuggestions.length > 0 && (
                  <div className="absolute left-0 right-0 top-full mt-1 z-30 bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] rounded-lg shadow-lg max-h-48 overflow-y-auto">
                    {cityToSuggestions.map((c) => (
                      <button
                        key={c.city_id}
                        type="button"
                        onClick={() => {
                          setCityTo(c.city_name);
                          setCityToId(c.city_id);
                          setShowToSuggestions(false);
                        }}
                        className="w-full text-left px-3 py-2 text-xs hover:bg-[#F4F5F6] dark:hover:bg-[#16181B] flex items-center justify-between"
                      >
                        <span>{c.city_name}</span>
                        <span className="text-[10px] text-[#88909E] dark:text-[#636B78]">ID: {c.city_id}</span>
                      </button>
                    ))}
                  </div>
                )}
                <input
                  type="text"
                  value={streetTo}
                  onChange={(e) => setStreetTo(e.target.value)}
                  placeholder="Склад выгрузки (РЦ База, ул. Ленина)..."
                  className="w-full h-8 px-3 text-xs mt-1.5 rounded-md border border-[#CBD0D8]/70 dark:border-[#3F4552]/70 bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF]"
                />
              </div>
            </div>
          </div>

          {/* Секция: Груз (Наименование, Вес, Объем) */}
          <div className="grid grid-cols-1 md:grid-cols-3 gap-3">
            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Груз:
              </label>
              <input
                type="text"
                value={cargoName}
                onChange={(e) => setCargoName(e.target.value)}
                placeholder="ТНП, Оборудование..."
                className="w-full h-8 px-2.5 text-xs rounded-md border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF]"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Вес (т):
              </label>
              <input
                type="number"
                step="0.5"
                value={weightTon}
                onChange={(e) => setWeightTon(parseFloat(e.target.value) || 0)}
                className="w-full h-8 px-2.5 text-xs rounded-md border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF]"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] mb-1">
                Объем (м³):
              </label>
              <input
                type="number"
                step="1"
                value={volumeM3}
                onChange={(e) => setVolumeM3(parseFloat(e.target.value) || 0)}
                className="w-full h-8 px-2.5 text-xs rounded-md border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF]"
              />
            </div>
          </div>

          {/* Секция 2: Ставки, маржа и кнопка -13% */}
          <div className="p-4 rounded-xl border border-amber-500/20 bg-amber-500/5 dark:bg-amber-500/10 space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-xs font-bold text-[#D97706] dark:text-[#F59E0B] uppercase tracking-wider flex items-center gap-1.5">
                <DollarSign className="w-4 h-4 text-[#D97706]" />
                Наша ставка и маржа
              </span>
              <div className="flex items-center gap-2">
                <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
                  Заказчик:{' '}
                  <b className="text-[#181A1F] dark:text-[#EAECEF]">
                    {donorRate.toLocaleString()} ₽
                  </b>
                </span>
              </div>
            </div>

            <div className="flex flex-wrap items-center gap-3">
              {/* Поле ввода нашей ставки */}
              <div className="relative w-44">
                <input
                  type="number"
                  step="1000"
                  value={ourRate}
                  onChange={(e) => setOurRate(parseFloat(e.target.value) || 0)}
                  className="w-full h-10 px-3 text-base font-bold font-mono text-[#D97706] dark:text-[#F59E0B] rounded-lg border-2 border-[#D97706] bg-[#FAFBFB] dark:bg-[#1C1F24] focus:outline-none"
                />
                <span className="absolute right-3 top-2.5 text-xs text-[#88909E] dark:text-[#636B78] font-bold">₽</span>
              </div>

              {/* Кнопка -13% */}
              <button
                type="button"
                onClick={handleApply13Nds}
                title="Рассчитать ставку перевозчика со снятием НДС и 13% маржой (НДС × 0.87)"
                className="h-10 px-3 rounded-lg bg-[#D97706] hover:bg-[#B45309] text-white text-xs font-bold flex items-center gap-1.5 shadow-xs transition-colors cursor-pointer"
              >
                <Zap className="w-3.5 h-3.5" />
                <span>-13% (НДС × 0.87)</span>
              </button>

              {/* Как у заказчика */}
              <button
                type="button"
                onClick={handleApplyDonorNoNds}
                className="h-10 px-3 rounded-lg bg-[#FAFBFB] dark:bg-[#1C1F24] hover:bg-[#F4F5F6] dark:hover:bg-[#16181B] border border-[#CBD0D8] dark:border-[#3F4552] text-xs font-medium text-[#5A606D] dark:text-[#9DA4B0] transition-colors cursor-pointer"
              >
                Как у донора
              </button>

              <div className="flex items-center gap-1">
                <button
                  type="button"
                  onClick={() => handleAdjustRate(5000)}
                  className="h-8 px-2 rounded bg-white dark:bg-[#1E232B] border border-[#CBD0D8] dark:border-[#3F4552] text-xs font-mono font-bold hover:bg-[#E2E8F0] dark:hover:bg-[#2B313C]"
                >
                  +5к
                </button>
                <button
                  type="button"
                  onClick={() => handleAdjustRate(-5000)}
                  className="h-8 px-2 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] text-xs font-mono font-bold hover:bg-[#F4F5F6] dark:hover:bg-[#16181B] text-[#181A1F] dark:text-[#EAECEF]"
                >
                  -5к
                </button>
              </div>
            </div>

            {/* Индикатор маржи */}
            <div className="pt-2 border-t border-amber-500/20 flex items-center justify-between">
              <div className="flex items-center gap-2">
                <span className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
                  Чистая маржа экспедитора:
                </span>
                <span
                  className={`text-sm font-bold font-mono px-2.5 py-0.5 rounded-full ${
                    marginRub >= 10000
                      ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-950 dark:text-emerald-300'
                      : marginRub > 0
                      ? 'bg-amber-100 text-amber-800 dark:bg-amber-950 dark:text-amber-300'
                      : 'bg-rose-100 text-rose-800 dark:bg-rose-950 dark:text-rose-300'
                  }`}
                >
                  {marginRub > 0 ? `+${marginRub.toLocaleString()}` : marginRub.toLocaleString()} ₽ (
                  {marginPct > 0 ? `+${marginPct}%` : `${marginPct}%`})
                </span>
              </div>
              <div className="text-[11px] font-medium flex items-center gap-1">
                {marginPct >= 13 ? (
                  <span className="text-emerald-600 dark:text-emerald-400 flex items-center gap-1">
                    <CheckCircle2 className="w-3.5 h-3.5" /> Отличная маржа
                  </span>
                ) : marginPct >= 5 ? (
                  <span className="text-amber-600 dark:text-amber-400 flex items-center gap-1">
                    <AlertTriangle className="w-3.5 h-3.5" /> Нормальная маржа
                  </span>
                ) : (
                  <span className="text-rose-600 dark:text-rose-400 flex items-center gap-1">
                    <AlertCircle className="w-3.5 h-3.5" /> Низкая маржа
                  </span>
                )}
              </div>
            </div>
          </div>

          {/* Секция 3: Даты погрузки */}
          <div className="grid grid-cols-3 gap-3 items-end">
            <div>
              <label className="block text-xs font-semibold text-[#475569] dark:text-[#94A3B8] mb-1">
                Дата погрузки (с):
              </label>
              <input
                type="date"
                value={firstDate}
                onChange={(e) => setFirstDate(e.target.value)}
                className="w-full h-8 px-2.5 text-xs rounded-md border border-[#CBD0D8] dark:border-[#3F4552] bg-white dark:bg-[#1E232B] text-[#0F172A] dark:text-white"
              />
            </div>
            <div>
              <label className="block text-xs font-semibold text-[#475569] dark:text-[#94A3B8] mb-1">
                Дата погрузки (по):
              </label>
              <input
                type="date"
                value={lastDate}
                onChange={(e) => setLastDate(e.target.value)}
                className="w-full h-8 px-2.5 text-xs rounded-md border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF]"
              />
            </div>
            <div className="flex items-center gap-2 pb-1.5">
              <input
                type="checkbox"
                id="chkReady"
                checked={isReadyToday}
                onChange={(e) => setIsReadyToday(e.target.checked)}
                className="w-4 h-4 accent-[#D97706] rounded cursor-pointer"
              />
              <label htmlFor="chkReady" className="text-xs font-medium cursor-pointer text-[#181A1F] dark:text-[#EAECEF]">
                Готов к погрузке сегодня
              </label>
            </div>
          </div>

          {/* Секция 4: Кузов и погрузка */}
          <div className="space-y-2">
            <label className="block text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0]">
              Тип кузова (выберите один или несколько):
            </label>
            <div className="flex flex-wrap gap-1.5">
              {TRUCK_TYPES.map((t) => {
                const isSelected = Boolean(selectedTruckBits & t.id);
                return (
                  <button
                    key={t.id}
                    type="button"
                    onClick={() => handleTruckToggle(t.id)}
                    className={`px-2.5 py-1 rounded text-xs font-medium transition-colors cursor-pointer border ${
                      isSelected
                        ? 'bg-[#D97706] text-white border-[#D97706]'
                        : 'bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#5A606D] dark:text-[#9DA4B0] border-[#CBD0D8] dark:border-[#3F4552] hover:bg-[#F4F5F6] dark:hover:bg-[#16181B]'
                    }`}
                  >
                    {isSelected && <Check className="w-3 h-3 inline mr-1" />}
                    {t.label}
                  </button>
                );
              })}
            </div>

            <div className="grid grid-cols-2 gap-4 pt-2">
              <div className="flex items-center gap-3 text-xs">
                <span className="font-semibold text-[#5A606D] dark:text-[#9DA4B0]">Погрузка:</span>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={loadTop} onChange={(e) => setLoadTop(e.target.checked)} />
                  <span>Верх</span>
                </label>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={loadSide} onChange={(e) => setLoadSide(e.target.checked)} />
                  <span>Бок</span>
                </label>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={loadBack} onChange={(e) => setLoadBack(e.target.checked)} />
                  <span>Зад</span>
                </label>
              </div>

              <div className="flex items-center gap-3 text-xs">
                <span className="font-semibold text-[#475569] dark:text-[#94A3B8]">Выгрузка:</span>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={unloadTop} onChange={(e) => setUnloadTop(e.target.checked)} />
                  <span>Верх</span>
                </label>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={unloadSide} onChange={(e) => setUnloadSide(e.target.checked)} />
                  <span>Бок</span>
                </label>
                <label className="flex items-center gap-1 cursor-pointer">
                  <input type="checkbox" checked={unloadBack} onChange={(e) => setUnloadBack(e.target.checked)} />
                  <span>Зад</span>
                </label>
              </div>
            </div>

            {/* Дополнительные требования к ТС */}
            <div className="flex items-center gap-4 pt-1 text-xs text-[#475569] dark:text-[#94A3B8]">
              <span className="font-semibold">Доп:</span>
              <label className="flex items-center gap-1 cursor-pointer">
                <input type="checkbox" checked={hasKoniki} onChange={(e) => setHasKoniki(e.target.checked)} />
                <span>Коники</span>
              </label>
              <label className="flex items-center gap-1 cursor-pointer">
                <input type="checkbox" checked={hasStsepka} onChange={(e) => setHasStsepka(e.target.checked)} />
                <span>Сцепка</span>
              </label>
              <label className="flex items-center gap-1 cursor-pointer">
                <input type="checkbox" checked={hasTir} onChange={(e) => setHasTir(e.target.checked)} />
                <span>TIR</span>
              </label>
              <label className="flex items-center gap-1 cursor-pointer">
                <input type="checkbox" checked={hasCmr} onChange={(e) => setHasCmr(e.target.checked)} />
                <span>CMR</span>
              </label>
            </div>
          </div>

          {/* Секция 5: Условия оплаты */}
          <div className="grid grid-cols-4 gap-3 items-center text-xs">
            <div className="flex items-center gap-1.5">
              <input
                type="checkbox"
                id="chkPayDays"
                checked={payDaysEnabled}
                onChange={(e) => setPayDaysEnabled(e.target.checked)}
              />
              <label htmlFor="chkPayDays" className="cursor-pointer">Срок (б/д):</label>
              <input
                type="number"
                value={payDays}
                onChange={(e) => setPayDays(parseInt(e.target.value) || 3)}
                disabled={!payDaysEnabled}
                className="w-12 h-7 px-1.5 text-center rounded border border-[#CBD0D8] dark:border-[#3F4552] bg-white dark:bg-[#1E232B]"
              />
            </div>

            <div className="flex items-center gap-1.5">
              <span>Аванс (%):</span>
              <input
                type="number"
                value={prepayPercent}
                onChange={(e) => setPrepayPercent(parseInt(e.target.value) || 0)}
                className="w-12 h-7 px-1.5 text-center rounded border border-[#CBD0D8] dark:border-[#3F4552] bg-white dark:bg-[#1E232B]"
              />
            </div>

            <label className="flex items-center gap-1.5 cursor-pointer">
              <input
                type="checkbox"
                checked={torgAllowed}
                onChange={(e) => setTorgAllowed(e.target.checked)}
              />
              <span>Торг возможен</span>
            </label>

            <label className="flex items-center gap-1.5 cursor-pointer">
              <input
                type="checkbox"
                checked={onUnloadPay}
                onChange={(e) => setOnUnloadPay(e.target.checked)}
              />
              <span>На выгрузке</span>
            </label>
          </div>

          {/* Секция 6: Внешнее и внутреннее примечания + Стелс-защита */}
          <div className="space-y-3">
            <div className="space-y-1">
              <label className="text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] flex items-center justify-between">
                <span>Внешнее примечание для биржи ATI.SU (публичное, контакты заказчика очищаются):</span>
                <span className="text-[10px] text-[#88909E]">Видят перевозчики</span>
              </label>
              <textarea
                rows={2}
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Тент 20т/82м3. Погрузка верх/бок/зад. Ремни."
                className="w-full p-2.5 text-xs rounded-lg border border-[#CBD0D8] dark:border-[#3F4552] bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706] focus:ring-1 focus:ring-amber-500/20"
              />
            </div>

            <div className="space-y-1">
              <label className="text-xs font-semibold text-[#5A606D] dark:text-[#9DA4B0] flex items-center justify-between">
                <span className="flex items-center gap-1.5 text-amber-600 dark:text-amber-400">
                  <Lock className="w-3.5 h-3.5" />
                  Внутренний комментарий (конфиденциально для логистов):
                </span>
                <span className="text-[10px] text-[#88909E]">ATI /comments</span>
              </label>
              <textarea
                rows={2}
                value={internalComment}
                onChange={(e) => setInternalComment(e.target.value)}
                placeholder="Контакты донора, особенности оплаты, заметки для сменщика..."
                className="w-full p-2.5 text-xs rounded-lg border border-amber-300 dark:border-amber-900/60 bg-[#FFFDF5] dark:bg-[#1F1E1A] text-[#181A1F] dark:text-[#EAECEF] focus:outline-none focus:border-[#D97706] focus:ring-1 focus:ring-amber-500/20"
              />
            </div>

            <div className="flex items-center gap-2 p-2.5 rounded-lg bg-emerald-500/10 border border-emerald-500/20 text-xs">
              <input
                type="checkbox"
                id="chkStealth"
                checked={stealthEnabled}
                onChange={(e) => setStealthEnabled(e.target.checked)}
                className="w-4 h-4 accent-emerald-600 rounded cursor-pointer"
              />
              <label htmlFor="chkStealth" className="flex items-center gap-1.5 cursor-pointer font-medium text-emerald-700 dark:text-emerald-300">
                <ShieldCheck className="w-4 h-4 text-emerald-600 dark:text-emerald-400" />
                Скрыть заявку от донора и конкурентов (Стелс-блэклист)
              </label>
            </div>
          </div>
        </div>

        {/* Футер */}
        <div className="px-5 py-3.5 border-t border-[#E5E7EB] dark:border-[#2E333D] bg-[#F4F5F6] dark:bg-[#16181B] flex items-center justify-between">
          <div className="text-xs text-[#5A606D] dark:text-[#9DA4B0]">
            Будет создана экспедиторская связка: <b>{donorRate.toLocaleString()} ₽ ➔ {ourRate.toLocaleString()} ₽</b>
          </div>

          <div className="flex items-center gap-2.5">
            <button
              type="button"
              onClick={onClose}
              disabled={isPublishing}
              className="px-4 py-2 text-xs font-medium rounded-lg text-[#5A606D] hover:text-[#181A1F] dark:text-[#9DA4B0] dark:hover:text-[#EAECEF] hover:bg-[#E5E7EB] dark:hover:bg-[#2E333D] transition-colors cursor-pointer"
            >
              Отмена
            </button>
            <button
              type="button"
              onClick={handlePublish}
              disabled={isPublishing}
              className="px-5 py-2 text-xs font-bold rounded-lg bg-[#D97706] hover:bg-[#B45309] text-white shadow-md flex items-center gap-2 disabled:opacity-50 transition-colors cursor-pointer"
            >
              {isPublishing ? (
                <>
                  <div className="w-3.5 h-3.5 border-2 border-white border-t-transparent rounded-full animate-spin" />
                  <span>Публикация на бирже...</span>
                </>
              ) : (
                <>
                  <Send className="w-3.5 h-3.5" />
                  <span>Опубликовать на бирже ATI.SU</span>
                </>
              )}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};
