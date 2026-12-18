import React, { useState } from 'react';
import {
  Search,
  Building2,
  Phone,
  Mail,
  ExternalLink,
  Plus,
  RefreshCw,
  ArrowRightLeft,
  Truck,
  Copy,
  Check,
  Star,
  ShieldAlert,
  ShieldCheck,
  AlertTriangle,
} from 'lucide-react';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { Badge } from '../ui/Badge';
import { EmptyState } from '../ui/EmptyState';
import { api } from '../../lib/api';

export interface FirmRadarViewProps {
  onCloneLoad?: (load: any) => void;
  onSelectFirmLoads?: (firmId: string) => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

export const FirmRadarView: React.FC<FirmRadarViewProps> = ({ onCloneLoad, onNotify }) => {
  const [query, setQuery] = useState<string>('');
  const [isSearching, setIsSearching] = useState<boolean>(false);
  const [foundFirm, setFoundFirm] = useState<any | null>(null);
  const [loads, setLoads] = useState<any[]>([]);
  const [copiedText, setCopiedText] = useState<string | null>(null);

  // Фильтры поиска
  const [cityFrom, setCityFrom] = useState<string>('');
  const [cityTo, setCityTo] = useState<string>('');
  const [radiusFrom, setRadiusFrom] = useState<string>('50');
  const [radiusTo, setRadiusTo] = useState<string>('50');
  const [weightFrom, setWeightFrom] = useState<string>('');
  const [weightTo, setWeightTo] = useState<string>('');
  const [volumeFrom, setVolumeFrom] = useState<string>('');
  const [volumeTo, setVolumeTo] = useState<string>('');
  const [rateKmFrom, setRateKmFrom] = useState<string>('');

  const [savedOwnerSuccess, setSavedOwnerSuccess] = useState<boolean>(false);

  const handleSearch = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!query.trim()) return;

    setIsSearching(true);
    setFoundFirm(null);
    setSavedOwnerSuccess(false);

    try {
      // 1. Проверяем, не номер ли это заявки ATI
      try {
        const searchRes = await api.searchDeskLoadByNumber(query.trim());
        if (searchRes.loads && searchRes.loads.length > 0) {
          setLoads(searchRes.loads);
        }
      } catch {
        // Игнорируем ошибку поиска заявки, продолжаем поиск контрагента
      }

      // 2. Реальный запрос к ATI через backend API
      const res = await api.lookupDeskFirm(query.trim());
      if (res.success && res.firm) {
        setFoundFirm({
          id: res.firm.ati_id || query.trim(),
          ati_id: res.firm.ati_id || query.trim(),
          name: res.firm.name || `Контрагент #${query.trim()}`,
          brand: res.firm.brand || res.firm.name || `Контрагент #${query.trim()}`,
          inn: res.firm.inn || '',
          city: res.firm.city || 'Не указан',
          rating: res.firm.rating || 5.0,
          claims_count: res.firm.claims_count || 0,
          recommendations_count: res.firm.recommendations_count || 0,
          traffic_light: res.firm.traffic_light || 'Green',
          score_desc: res.firm.score_desc || '',
          contacts: (res.firm.contacts || []).map((c: any) => ({
            name: c.full_name || c.name || c.position || 'Контактное лицо',
            phone: c.phone || '',
            email: c.email || '',
            position: c.position || '',
          })),
        });
        onNotify?.('success', `Данные контрагента «${res.firm.brand || res.firm.name}» получены`);
      } else {
        onNotify?.('info', `Контрагент по запросу «${query.trim()}» не найден на ATI.SU`);
      }
    } catch (err: any) {
      console.error('Search firm error:', err);
      onNotify?.('error', err.message || 'Ошибка поиска фирмы на ATI');
    } finally {
      setIsSearching(false);
    }
  };

  const handleSaveToOwners = async () => {
    if (!foundFirm) return;
    try {
      await api.saveDeskOwner({
        ati_id: String(foundFirm.id),
        name: foundFirm.name,
        brand: foundFirm.brand,
        inn: foundFirm.inn,
        city: foundFirm.city,
        rating: foundFirm.rating,
        claims_count: foundFirm.claims_count,
        recommendations_count: foundFirm.recommendations_count,
        traffic_light: foundFirm.traffic_light,
        contacts_json: JSON.stringify(foundFirm.contacts || []),
        is_tracked: true,
      });
      setSavedOwnerSuccess(true);
      onNotify?.('success', `Контрагент «${foundFirm.brand || foundFirm.name}» сохранён в базу заказчиков`);
      setTimeout(() => setSavedOwnerSuccess(false), 3000);
    } catch (err: any) {
      console.error('Save to owners error:', err);
      onNotify?.('error', err.message || 'Ошибка сохранения контрагента');
    }
  };

  const handleSwapCities = () => {
    const temp = cityFrom;
    setCityFrom(cityTo);
    setCityTo(temp);
  };

  const handleCopy = (text: string) => {
    void navigator.clipboard.writeText(text);
    setCopiedText(text);
    setTimeout(() => setCopiedText(null), 1500);
  };

  return (
    <div className="flex-1 flex flex-col h-full bg-[#F4F5F6] dark:bg-[#16181B] overflow-hidden">
      {/* Шапка и поисковая строка */}
      <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] border-b border-[#E5E7EB] dark:border-[#2E333D] px-6 py-3 space-y-2.5 shrink-0">
        {/* Форма поиска */}
        <form onSubmit={handleSearch} className="flex items-center gap-2">
          <div className="relative flex-1">
            <Search className="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2 text-[#94A3B8]" />
            <Input
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Введите ATI ID фирмы (например: 1865100), номер заявки (например: DAQ43755) или ИНН..."
              className="pl-9 h-8 text-xs bg-[#FAFBFB] dark:bg-[#16181B] border-[#E5E7EB] dark:border-[#2E333D] text-[#181A1F] dark:text-[#EAECEF]"
            />
          </div>
          <Button
            type="submit"
            variant="primary"
            size="sm"
            disabled={isSearching}
            className="h-8 px-4 text-xs gap-1.5"
          >
            {isSearching ? <RefreshCw className="w-3.5 h-3.5 animate-spin" /> : <Search className="w-3.5 h-3.5" />}
            Найти на ATI
          </Button>
        </form>

        {/* Всегда видимая панель фильтров */}
        <div className="flex flex-wrap items-center gap-2.5 text-xs pt-0.5">
          {/* Пункт погрузки (+км) */}
          <div className="flex items-center gap-1">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Откуда:</span>
            <Input
              value={cityFrom}
              onChange={(e) => setCityFrom(e.target.value)}
              placeholder="Москва"
              className="h-7 w-28 text-xs bg-white dark:bg-[#121417] border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <Input
              value={radiusFrom}
              onChange={(e) => setRadiusFrom(e.target.value)}
              placeholder="км"
              className="h-7 w-12 text-xs text-center bg-white dark:bg-[#121417] border-[#E5E7EB] dark:border-[#2E333D]"
              title="Радиус (км)"
            />
          </div>

          {/* Пункт выгрузки (+км) + Swap */}
          <div className="flex items-center gap-1">
            <button
              type="button"
              onClick={handleSwapCities}
              className="text-[#64748B] hover:text-[#181A1F] dark:text-[#94A3B8] dark:hover:text-[#EAECEF] p-1 rounded hover:bg-black/5 dark:hover:bg-white/5 cursor-pointer"
              title="Поменять города местами"
            >
              <ArrowRightLeft className="w-3 h-3" />
            </button>
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Куда:</span>
            <Input
              value={cityTo}
              onChange={(e) => setCityTo(e.target.value)}
              placeholder="Екатеринбург"
              className="h-7 w-28 text-xs bg-white dark:bg-[#121417] border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <Input
              value={radiusTo}
              onChange={(e) => setRadiusTo(e.target.value)}
              placeholder="км"
              className="h-7 w-12 text-xs text-center bg-white dark:bg-[#121417] border-[#E5E7EB] dark:border-[#2E333D]"
              title="Радиус (км)"
            />
          </div>

          {/* Вес: от - до (т) */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Вес (т):</span>
            <input
              type="number"
              value={weightFrom}
              onChange={(e) => setWeightFrom(e.target.value)}
              placeholder="от"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#121417] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <span>—</span>
            <input
              type="number"
              value={weightTo}
              onChange={(e) => setWeightTo(e.target.value)}
              placeholder="до"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#121417] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>

          {/* Объём: от - до (м³) */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Объём (м³):</span>
            <input
              type="number"
              value={volumeFrom}
              onChange={(e) => setVolumeFrom(e.target.value)}
              placeholder="от"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#121417] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
            <span>—</span>
            <input
              type="number"
              value={volumeTo}
              onChange={(e) => setVolumeTo(e.target.value)}
              placeholder="до"
              className="w-14 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#121417] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>

          {/* Ставка от (₽/км) */}
          <div className="flex items-center gap-1 text-[#64748B] dark:text-[#94A3B8]">
            <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">Ставка от (₽/км):</span>
            <input
              type="number"
              value={rateKmFrom}
              onChange={(e) => setRateKmFrom(e.target.value)}
              placeholder="85"
              className="w-16 h-7 text-xs text-center px-1 rounded bg-white dark:bg-[#121417] text-[#181A1F] dark:text-[#EAECEF] border border-[#E5E7EB] dark:border-[#2E333D]"
            />
          </div>
        </div>
      </div>

      {/* Основной контент */}
      <div className="flex-1 overflow-auto p-6 space-y-4">
        {/* Карточка найденной фирмы */}
        {foundFirm && (
          <div className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] shadow-xs p-4">
            <div className="flex items-start justify-between gap-4 mb-3">
              <div className="flex items-start gap-3">
                <div className="w-10 h-10 rounded-lg bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 flex items-center justify-center font-bold text-lg shrink-0">
                  <Building2 className="w-5 h-5" />
                </div>
                <div>
                  <div className="flex items-center gap-2">
                    <h2 className="text-sm font-bold text-[#181A1F] dark:text-[#EAECEF]">
                      {foundFirm.brand || foundFirm.name}
                    </h2>
                    {foundFirm.traffic_light === 'Red' ? (
                      <Badge variant="danger" className="text-xs gap-1">
                        <ShieldAlert className="w-3.5 h-3.5" /> Светофор: Высокий риск
                      </Badge>
                    ) : foundFirm.traffic_light === 'Yellow' ? (
                      <Badge variant="warning" className="text-xs gap-1">
                        <AlertTriangle className="w-3.5 h-3.5" /> Светофор: Внимание
                      </Badge>
                    ) : (
                      <Badge variant="success" className="text-xs gap-1">
                        <ShieldCheck className="w-3.5 h-3.5" /> Светофор: Надёжный
                      </Badge>
                    )}
                  </div>
                  <div className="flex items-center gap-3 text-xs text-[#64748B] dark:text-[#94A3B8] mt-0.5">
                    <span>ATI ID: <b className="text-[#181A1F] dark:text-[#EAECEF]">{foundFirm.id}</b></span>
                    {foundFirm.inn && <span>ИНН: <b className="text-[#181A1F] dark:text-[#EAECEF]">{foundFirm.inn}</b></span>}
                    <span>Город: <b className="text-[#181A1F] dark:text-[#EAECEF]">{foundFirm.city}</b></span>
                    <span className="text-amber-500 font-bold flex items-center gap-0.5">
                      <Star className="w-3 h-3 fill-amber-500 text-amber-500" /> {Number(foundFirm.rating || 5).toFixed(1)}
                    </span>
                    {foundFirm.claims_count > 0 ? (
                      <span className="text-rose-600 font-bold flex items-center gap-0.5">
                        <AlertTriangle className="w-3 h-3" /> {foundFirm.claims_count} прет.
                      </span>
                    ) : (
                      <span className="text-zinc-400">0 прет.</span>
                    )}
                    <span className="text-emerald-600 dark:text-emerald-400 font-medium">+{foundFirm.recommendations_count || 0} реком.</span>
                  </div>
                </div>
              </div>

              <div className="flex items-center gap-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={handleSaveToOwners}
                  className={`text-xs gap-1.5 h-8 ${
                    savedOwnerSuccess ? 'border-emerald-500 text-emerald-600' : ''
                  }`}
                >
                  {savedOwnerSuccess ? <Check className="w-3.5 h-3.5" /> : <Plus className="w-3.5 h-3.5" />}
                  {savedOwnerSuccess ? 'Сохранён в базу!' : 'Сохранить в заказчики'}
                </Button>
                <a
                  href={`https://ati.su/firms/${foundFirm.id}/info`}
                  target="_blank"
                  rel="noreferrer"
                  className="inline-flex items-center gap-1 text-xs text-amber-600 dark:text-amber-400 hover:underline p-1.5"
                >
                  Карточка ATI.SU <ExternalLink className="w-3 h-3" />
                </a>
              </div>
            </div>

            {/* Контакты логистов фирмы */}
            {foundFirm.contacts && foundFirm.contacts.length > 0 && (
              <div className="mt-3 pt-3 border-t border-[#E5E7EB] dark:border-[#2E333D] grid grid-cols-1 md:grid-cols-2 gap-3">
                {foundFirm.contacts.map((c: any, idx: number) => (
                  <div
                    key={idx}
                    className="p-2.5 rounded-lg bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] flex items-center justify-between"
                  >
                    <div>
                      <div className="font-semibold text-xs text-[#181A1F] dark:text-[#EAECEF]">{c.name}</div>
                      <div className="text-[11px] text-[#64748B] dark:text-[#94A3B8] flex items-center gap-2 mt-0.5">
                        <span className="flex items-center gap-1">
                          <Phone className="w-3 h-3 text-amber-500" /> {c.phone}
                        </span>
                        <span className="flex items-center gap-1">
                          <Mail className="w-3 h-3 text-[#64748B]" /> {c.email}
                        </span>
                      </div>
                    </div>
                    <div className="flex items-center gap-1">
                      <button
                        onClick={() => handleCopy(c.phone)}
                        className="p-1 rounded text-[#64748B] hover:text-amber-500 cursor-pointer"
                        title="Скопировать телефон"
                      >
                        {copiedText === c.phone ? <Check className="w-3.5 h-3.5 text-emerald-500" /> : <Copy className="w-3.5 h-3.5" />}
                      </button>
                      <a
                        href={`https://wa.me/${c.phone.replace(/[^0-9]/g, '')}`}
                        target="_blank"
                        rel="noreferrer"
                        className="px-2 py-0.5 rounded bg-emerald-600 text-white text-[11px] font-semibold hover:bg-emerald-700"
                      >
                        WhatsApp
                      </a>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* Список грузов (если искали по номеру или загрузили фирму) */}
        <div>
          <div className="flex items-center justify-between mb-3">
            <h3 className="text-xs font-bold text-[#64748B] dark:text-[#94A3B8] uppercase tracking-wide">
              {loads.length > 0 ? `Найдено активных заявок (${loads.length} шт.)` : 'Активные грузы биржи'}
            </h3>
          </div>

          {loads.length === 0 ? (
            <EmptyState
              icon={Truck}
              title="Введите номер заявки или ATI ID фирмы в строку поиска"
              description="Терминал произведёт поиск по активным кэшированным данным и шлюзу ATI.SU"
              className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] py-12"
            />
          ) : (
            <div className="space-y-3">
              {loads.map((ld: any, idx: number) => (
                <div
                  key={idx}
                  className="bg-[#FAFBFB] dark:bg-[#1C1F24] rounded-xl border border-[#E5E7EB] dark:border-[#2E333D] p-4 shadow-xs flex items-center justify-between"
                >
                  <div className="space-y-1">
                    <div className="flex items-center gap-2">
                      <span className="font-bold text-sm text-[#181A1F] dark:text-[#EAECEF]">
                        № {ld.our_load_number || ld.load_number || 'б/н'}
                      </span>
                      <Badge variant="neutral" className="text-xs">
                        {ld.route_from || 'Погрузка'} ➔ {ld.route_to || 'Выгрузка'}
                      </Badge>
                    </div>
                    <div className="text-xs text-[#64748B] dark:text-[#94A3B8]">
                      Ставка: <b className="text-emerald-600 font-mono">{ld.our_rate || ld.donor_rate_nds || 0} ₽</b> • Донор: <b>{ld.donor_firm_name || 'Биржа ATI'}</b>
                    </div>
                  </div>

                  {onCloneLoad && (
                    <Button
                      variant="primary"
                      size="sm"
                      onClick={() => onCloneLoad(ld)}
                      className="text-xs gap-1"
                    >
                      <Plus className="w-3.5 h-3.5" /> Клонировать
                    </Button>
                  )}
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
