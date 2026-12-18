import React, { useState, useEffect, useCallback, useMemo } from 'react';
import {
  Building2,
  Radio,
  RefreshCw,
  Trash2,
  Scale,
  Plus,
  Copy,
  Check,
  ExternalLink,
  Maximize2,
  Minimize2,
  Truck,
  MapPin,
  Star,
  ThumbsUp,
  Coins,
  TrendingUp,
  Navigation,
  Box,
  Bell,
  X,
  RotateCcw,
} from 'lucide-react';
import { api } from '../../lib/api';
import type { CargoOwner, OwnerRadarEvent, CompareDiffItem, ATIOrder } from '../../types';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';
import { Badge } from '../ui/Badge';
import { SearchInput } from '../ui/SearchInput';
import { EmptyState } from '../ui/EmptyState';
import { OwnerRadarCard } from './OwnerRadarCard';
import { CompareOwnerModal } from './CompareOwnerModal';
import { AddOwnerModal } from './AddOwnerModal';

export interface CargoOwnersViewProps {
  onCloneLoad?: (order: ATIOrder) => void;
  onOpenOrder?: (loadNumber: string) => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
}

interface ParsedContact {
  name: string;
  phone: string;
  email?: string;
  messengers?: string;
}

const CAR_BODY_TYPES = [
  'Все кузова',
  'Тент',
  'Рефрижератор',
  'Изотерм',
  'Бортовой',
  'Фургон',
  'Шаланда',
  'Самосвал',
  'Контейнеровоз',
  'Трал',
  'Цистерна',
  'Площадка',
];

export const CargoOwnersView: React.FC<CargoOwnersViewProps> = ({ onCloneLoad, onNotify }) => {
  const [owners, setOwners] = useState<CargoOwner[]>([]);
  const [events, setEvents] = useState<OwnerRadarEvent[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(false);
  const [isPolling, setIsPolling] = useState<boolean>(false);

  // Поиск по базе грузовладельцев
  const [ownerSearchQuery, setOwnerSearchQuery] = useState<string>('');

  // Полноэкранный режим ленты (скрыть базу предприятий)
  const [isFullscreenFeed, setIsFullscreenFeed] = useState<boolean>(false);

  // Фильтрация ленты событий
  const [filterCityFrom, setFilterCityFrom] = useState<string>('');
  const [filterRadiusFrom, setFilterRadiusFrom] = useState<string>('');
  const [filterRateFrom, setFilterRateFrom] = useState<string>('');
  const [filterRateTo, setFilterRateTo] = useState<string>('');
  const [filterKmFrom, setFilterKmFrom] = useState<string>('50');
  const [filterKmTo, setFilterKmTo] = useState<string>('');
  const [filterDistTo, setFilterDistTo] = useState<string>('');

  const [filterCityTo, setFilterCityTo] = useState<string>('');
  const [filterRadiusTo, setFilterRadiusTo] = useState<string>('');
  const [filterCarType, setFilterCarType] = useState<string>('Все кузова');
  const [filterWeightFrom, setFilterWeightFrom] = useState<string>('');
  const [filterWeightTo, setFilterWeightTo] = useState<string>('');
  const [filterVolumeFrom, setFilterVolumeFrom] = useState<string>('');
  const [filterVolumeTo, setFilterVolumeTo] = useState<string>('');
  const [notifyFiltered, setNotifyFiltered] = useState<boolean>(false);

  // Быстрый фильтр по выбранной фирме из таблицы
  const [selectedFirmFilter, setSelectedFirmFilter] = useState<string | null>(null);

  // Состояние развернутых карточек событий (id -> boolean)
  const [expandedCards, setExpandedCards] = useState<Record<number, boolean>>({});

  // Буфер копирования
  const [copiedId, setCopiedId] = useState<string | null>(null);
  const [copiedPhone, setCopiedPhone] = useState<string | null>(null);

  const handleCopyPhone = (phone: string, e: React.MouseEvent) => {
    e.stopPropagation();
    const clean = phone.replace(/[^\d+]/g, '');
    void navigator.clipboard.writeText(clean || phone);
    setCopiedPhone(phone);
    setTimeout(() => setCopiedPhone(null), 2000);
  };

  // Диалог сравнения с ATI
  const [compareModalOpen, setCompareModalOpen] = useState<boolean>(false);
  const [comparingOwner, setComparingOwner] = useState<CargoOwner | null>(null);
  const [compareDiffs, setCompareDiffs] = useState<CompareDiffItem[]>([]);
  const [isComparing, setIsComparing] = useState<boolean>(false);

  // Диалог добавления фирмы
  const [addModalOpen, setAddModalOpen] = useState<boolean>(false);

  // Загрузка данных
  const loadData = useCallback(async () => {
    setIsLoading(true);
    try {
      const [ownersRes, eventsRes] = await Promise.all([
        api.getDeskOwners().catch(() => ({ owners: [], total: 0, tracked_count: 0 })),
        api.getDeskRadarEvents(100).catch(() => ({ events: [], total: 0 })),
      ]);
      setOwners(ownersRes.owners || []);
      setEvents(eventsRes.events || []);
    } catch (err) {
      console.error('Failed to load cargo owners or radar events:', err);
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  // Фоновый опрос ленты каждые 45 секунд
  useEffect(() => {
    const timer = setInterval(() => {
      void api
        .getDeskRadarEvents(100)
        .then((res) => {
          if (res.events) setEvents(res.events);
        })
        .catch(() => {});
    }, 45000);
    return () => clearInterval(timer);
  }, []);

  const handlePollRadar = async () => {
    setIsPolling(true);
    try {
      const res = await api.pollDeskRadar();
      onNotify?.('success', res.message || 'Радар заказчиков успешно опрошен');
      await loadData();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка опроса радара');
    } finally {
      setIsPolling(false);
    }
  };

  const handleClearFeed = async () => {
    if (!window.confirm('Очистить оперативную ленту событий радара?')) return;
    try {
      await api.clearDeskRadarEvents();
      setEvents([]);
      onNotify?.('info', 'Лента радара очищена');
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка очистки ленты');
    }
  };

  const handleToggleTracking = async (atiId: string, currentState: boolean) => {
    try {
      await api.toggleDeskOwnerTracking(atiId, !currentState);
      setOwners((prev) =>
        prev.map((o) => (o.ati_id === atiId ? { ...o, is_tracked: !currentState } : o))
      );
      onNotify?.('info', `Слежение ${!currentState ? 'включено' : 'отключено'} для фирмы #${atiId}`);
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка обновления слежения');
    }
  };

  const handleDeleteOwner = async (atiId: string, firmName: string) => {
    if (!window.confirm(`Удалить заказчика «${firmName}» (ATI ID: ${atiId}) из базы?`)) {
      return;
    }
    try {
      await api.deleteDeskOwner(atiId);
      setOwners((prev) => prev.filter((o) => o.ati_id !== atiId));
      onNotify?.('success', `Заказчик «${firmName}» удален из базы`);
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка удаления заказчика');
    }
  };

  const handleOpenCompare = async (owner: CargoOwner) => {
    setComparingOwner(owner);
    setCompareModalOpen(true);
    setIsComparing(true);
    try {
      const res = await api.compareDeskOwner(owner.ati_id);
      setCompareDiffs(res.differences || []);
    } catch (err) {
      console.error('Compare owner error:', err);
      setCompareDiffs([]);
    } finally {
      setIsComparing(false);
    }
  };

  const handleSaveNewOwner = async (atiId: string, firmName: string, inn: string, city: string) => {
    try {
      await api.saveDeskOwner({
        ati_id: atiId,
        name: firmName || `Контрагент #${atiId}`,
        inn: inn,
        city: city,
        is_tracked: true,
      });
      onNotify?.('success', `Контрагент #${atiId} добавлен и взят на радар`);
      await loadData();
    } catch (err: any) {
      onNotify?.('error', err.message || 'Ошибка сохранения контрагента');
      throw err;
    }
  };

  const handleCopy = (text: string, id: string) => {
    void navigator.clipboard.writeText(text);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 1500);
  };

  const toggleCardExpanded = (id: number) => {
    setExpandedCards((prev) => ({ ...prev, [id]: !prev[id] }));
  };

  const handleResetFilters = () => {
    setFilterCityFrom('');
    setFilterRadiusFrom('');
    setFilterRateFrom('');
    setFilterRateTo('');
    setFilterKmFrom('');
    setFilterKmTo('');
    setFilterDistTo('');
    setFilterCityTo('');
    setFilterRadiusTo('');
    setFilterCarType('Все кузова');
    setFilterWeightFrom('');
    setFilterWeightTo('');
    setFilterVolumeFrom('');
    setFilterVolumeTo('');
    setSelectedFirmFilter(null);
  };

  // Адаптер события радара в заказ для стелс-клонирования
  const handleCloneRadarEvent = (evt: OwnerRadarEvent) => {
    if (!onCloneLoad) return;

    let rateNds = 0;
    let rateNoNds = 0;
    const ndsMatch = evt.rate_info.match(/([\d\s]+)\s*₽\s*с\s*НДС/i);
    if (ndsMatch) rateNds = parseFloat(ndsMatch[1].replace(/\s/g, ''));
    const noNdsMatch = evt.rate_info.match(/([\d\s]+)\s*₽\s*без\s*НДС/i);
    if (noNdsMatch) rateNoNds = parseFloat(noNdsMatch[1].replace(/\s/g, ''));
    if (rateNds === 0 && rateNoNds === 0) {
      const numMatch = evt.rate_info.match(/([\d\s]+)/);
      if (numMatch) rateNds = parseFloat(numMatch[1].replace(/\s/g, ''));
    }

    let from = '';
    let to = '';
    if (evt.route.includes('➔')) {
      const parts = evt.route.split('➔');
      from = parts[0].trim();
      to = parts[1].trim();
    } else if (evt.route.includes('->')) {
      const parts = evt.route.split('->');
      from = parts[0].trim();
      to = parts[1].trim();
    } else {
      from = evt.route;
    }

    const order: ATIOrder = {
      id: `radar-${evt.id}`,
      company_id: evt.company_id || '',
      ati_order_id: evt.load_id || evt.load_number,
      order_number: evt.load_number || 'б/н',
      status: 'new',
      route_from: from,
      route_to: to,
      cargo_info: evt.cargo_info,
      rate_nds: rateNds,
      rate_nonds: rateNoNds,
      distance_km: evt.distance,
      rate_per_km: parseFloat((evt.rate_per_km || '').replace(/[^\d.]/g, '')) || 0,
      shipper_info: evt.firm_name,
      donor_load_id: evt.load_id,
      donor_rate: rateNds || rateNoNds,
      margin_rub: 0,
      state_hash: '',
      created_at: evt.created_at,
      updated_at: evt.created_at,
    };

    onCloneLoad(order);
  };

  // Парсинг контактов
  const parseContacts = (contactsJson: string): ParsedContact[] => {
    if (!contactsJson) return [];
    try {
      const parsed = JSON.parse(contactsJson);
      if (Array.isArray(parsed)) return parsed;
    } catch {
      // quiet
    }
    return [];
  };

  // Фильтрация базы заказчиков
  const filteredOwners = useMemo(() => {
    if (!ownerSearchQuery.trim()) return owners;
    const q = ownerSearchQuery.toLowerCase();
    return owners.filter(
      (o) =>
        o.name.toLowerCase().includes(q) ||
        o.brand.toLowerCase().includes(q) ||
        o.ati_id.toLowerCase().includes(q) ||
        o.inn.toLowerCase().includes(q) ||
        o.city.toLowerCase().includes(q)
    );
  }, [owners, ownerSearchQuery]);

  // Фильтрация событий оперативной ленты
  const filteredEvents = useMemo(() => {
    return events.filter((e) => {
      // Фильтр по выбранной фирме
      if (selectedFirmFilter) {
        const firmMatch =
          e.firm_name.toLowerCase().includes(selectedFirmFilter.toLowerCase()) ||
          selectedFirmFilter.toLowerCase().includes(e.firm_name.toLowerCase());
        if (!firmMatch) return false;
      }

      // Город погрузки
      if (filterCityFrom.trim()) {
        const qCityFrom = filterCityFrom.toLowerCase().trim();
        const routeParts = e.route.split(/➔|->/);
        const fromCity = (routeParts[0] || '').toLowerCase();
        if (!fromCity.includes(qCityFrom)) return false;
      }

      // Город выгрузки
      if (filterCityTo.trim()) {
        const qCityTo = filterCityTo.toLowerCase().trim();
        const routeParts = e.route.split(/➔|->/);
        const toCity = (routeParts[1] || '').toLowerCase();
        if (!toCity.includes(qCityTo)) return false;
      }

      // Ставка ₽
      if (filterRateFrom.trim() || filterRateTo.trim()) {
        const numMatch = e.rate_info.match(/(\d+(?:\s\d+)*)/g);
        if (numMatch && numMatch.length > 0) {
          const rates = numMatch.map((r) => parseFloat(r.replace(/\s/g, ''))).filter((n) => !isNaN(n));
          const maxRate = Math.max(...rates, 0);
          if (filterRateFrom.trim()) {
            const minVal = parseFloat(filterRateFrom.replace(/\s/g, ''));
            if (!isNaN(minVal) && maxRate < minVal) return false;
          }
          if (filterRateTo.trim()) {
            const maxVal = parseFloat(filterRateTo.replace(/\s/g, ''));
            if (!isNaN(maxVal) && maxRate > maxVal) return false;
          }
        }
      }

      // Тариф ₽/км
      if (filterKmFrom.trim() || filterKmTo.trim()) {
        const kmMatch = e.rate_per_km.match(/(\d+(?:[.,]\d+)?)/g);
        if (kmMatch && kmMatch.length > 0) {
          const kmRates = kmMatch.map((k) => parseFloat(k.replace(',', '.'))).filter((n) => !isNaN(n));
          const maxKm = Math.max(...kmRates, 0);
          if (filterKmFrom.trim()) {
            const minKm = parseFloat(filterKmFrom);
            if (!isNaN(minKm) && maxKm < minKm) return false;
          }
          if (filterKmTo.trim()) {
            const maxKmVal = parseFloat(filterKmTo);
            if (!isNaN(maxKmVal) && maxKm > maxKmVal) return false;
          }
        }
      }

      // Дистанция рейса
      if (filterDistTo.trim()) {
        const maxDist = parseFloat(filterDistTo);
        if (!isNaN(maxDist) && e.distance > 0 && e.distance > maxDist) return false;
      }

      // Кузов
      if (filterCarType !== 'Все кузова') {
        const combined = `${e.cargo_info} ${e.raw_json}`.toLowerCase();
        if (!combined.includes(filterCarType.toLowerCase())) return false;
      }

      // Вес (т)
      if (filterWeightFrom.trim() || filterWeightTo.trim()) {
        const wMatch = e.cargo_info.match(/(\d+(?:[.,]\d+)?)\s*т/i);
        if (wMatch) {
          const weight = parseFloat(wMatch[1].replace(',', '.'));
          if (filterWeightFrom.trim() && weight < parseFloat(filterWeightFrom)) return false;
          if (filterWeightTo.trim() && weight > parseFloat(filterWeightTo)) return false;
        }
      }

      // Объём (м³)
      if (filterVolumeFrom.trim() || filterVolumeTo.trim()) {
        const vMatch = e.cargo_info.match(/(\d+(?:[.,]\d+)?)\s*м[³3]/i);
        if (vMatch) {
          const vol = parseFloat(vMatch[1].replace(',', '.'));
          if (filterVolumeFrom.trim() && vol < parseFloat(filterVolumeFrom)) return false;
          if (filterVolumeTo.trim() && vol > parseFloat(filterVolumeTo)) return false;
        }
      }

      return true;
    });
  }, [
    events,
    selectedFirmFilter,
    filterCityFrom,
    filterCityTo,
    filterRateFrom,
    filterRateTo,
    filterKmFrom,
    filterKmTo,
    filterDistTo,
    filterCarType,
    filterWeightFrom,
    filterWeightTo,
    filterVolumeFrom,
    filterVolumeTo,
  ]);

  const trackedCount = owners.filter((o) => o.is_tracked).length;

  return (
    <div className="flex-1 flex flex-col h-full bg-[var(--bg-canvas)] overflow-hidden text-[var(--text-primary)]">
      {/* 1. ВЕРХНЯЯ СЕКЦИЯ: База проверенных грузовладельцев (Скрывается при полноэкранной ленте) */}
      {!isFullscreenFeed && (
        <div className="bg-[var(--bg-surface)] border-b border-[var(--border-subtle)] shadow-xs flex flex-col shrink-0 max-h-[46%] transition-all">
          {/* Шапка таблицы предприятий */}
          <div className="px-5 py-3 border-b border-[var(--border-subtle)] flex items-center justify-between gap-4 bg-[var(--bg-surface)]">
            <div className="flex items-center gap-2.5">
              <h2 className="text-sm font-semibold text-[var(--text-primary)]">
                База заказчиков
              </h2>
              <span className="font-mono text-xs px-2.5 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-secondary)] font-medium border border-[var(--border-subtle)]">
                {owners.length}
              </span>
            </div>

            <div className="flex items-center gap-2">
              <div className="w-64">
                <SearchInput
                  value={ownerSearchQuery}
                  onChangeValue={setOwnerSearchQuery}
                  placeholder="Поиск по названию, коду ATI, ИНН..."
                  sizeVariant="sm"
                />
              </div>

              <Button
                variant="pill"
                size="sm"
                onClick={loadData}
                disabled={isLoading}
                className="text-xs gap-1.5 h-8"
              >
                <RefreshCw className={`w-3.5 h-3.5 opacity-80 ${isLoading ? 'animate-spin' : ''}`} />
                <span>Обновить</span>
              </Button>

              <Button
                variant="primary"
                size="sm"
                onClick={() => setAddModalOpen(true)}
                className="text-xs gap-1.5 h-8 font-semibold"
              >
                <Plus className="w-3.5 h-3.5" />
                <span>Добавить фирму</span>
              </Button>
            </div>
          </div>

          {/* Таблица предприятий */}
          <div className="overflow-auto flex-1">
            <table className="w-full text-left text-xs border-collapse">
              <thead className="sticky top-0 bg-[var(--bg-surface)] text-[var(--text-secondary)] text-[11px] font-medium border-b border-[var(--border-subtle)] z-10 shadow-xs">
                <tr>
                  <th className="py-2.5 px-3 w-10 text-center whitespace-nowrap">#</th>
                  <th className="py-2.5 px-3 min-w-[200px] whitespace-nowrap">Компания / ATI ID</th>
                  <th className="py-2.5 px-3 min-w-[140px] whitespace-nowrap">Город / ИНН</th>
                  <th className="py-2.5 px-3 w-36 whitespace-nowrap">Надёжность</th>
                  <th className="py-2.5 px-3 min-w-[150px] whitespace-nowrap">Логист</th>
                  <th className="py-2.5 px-3 min-w-[160px] whitespace-nowrap">Телефон</th>
                  <th className="py-2.5 px-3 w-32 text-center whitespace-nowrap">Обновлено</th>
                  <th className="py-2.5 px-3 min-w-[280px] text-right whitespace-nowrap">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-subtle)]">
                {filteredOwners.length === 0 ? (
                  <tr>
                    <td colSpan={8} className="py-8 text-center">
                      <EmptyState
                        icon={Building2}
                        title="Заказчики не найдены"
                        description="Добавьте контрагента в базу или измените поисковый запрос"
                        actionLabel={ownerSearchQuery ? "Сбросить поиск" : "Добавить фирму"}
                        onAction={() => (ownerSearchQuery ? setOwnerSearchQuery('') : setAddModalOpen(true))}
                      />
                    </td>
                  </tr>
                ) : (
                  filteredOwners.map((owner, idx) => {
                    const contacts = parseContacts(owner.contacts_json);
                    const isTracked = owner.is_tracked;
                    const hasClaims = owner.claims_count > 0;
                    const isSelected = selectedFirmFilter === owner.name;

                    return (
                      <tr
                        key={owner.ati_id}
                        className={`hover:bg-[var(--bg-elevated)] transition-colors ${
                          isSelected ? 'bg-zinc-100/50 dark:bg-zinc-800/30' : ''
                        }`}
                      >
                        {/* 1. Номер */}
                        <td className="py-2.5 px-3 text-center text-[var(--text-tertiary)] font-mono text-xs whitespace-nowrap">
                          {idx + 1}
                        </td>

                        {/* 2. Компания и ATI ID */}
                        <td className="py-2.5 px-3 whitespace-nowrap">
                          <div className="font-semibold text-[var(--text-primary)] text-xs" title={owner.brand || owner.name}>
                            {owner.brand || owner.name}
                          </div>
                          <div className="text-xs text-[var(--text-tertiary)] flex items-center gap-1.5 mt-0.5">
                            <span className="font-mono">ATI: {owner.ati_id}</span>
                            <a
                              href={`https://ati.su/firms/${owner.ati_id}/info`}
                              target="_blank"
                              rel="noreferrer"
                              className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] inline-flex items-center"
                              title="Открыть карточку фирмы на бирже ATI.SU"
                            >
                              <ExternalLink className="w-3 h-3 ml-0.5" />
                            </a>
                          </div>
                        </td>

                        {/* 3. Город и ИНН */}
                        <td className="py-2.5 px-3 text-[var(--text-secondary)] whitespace-nowrap text-xs">
                          <div className="font-medium text-[var(--text-primary)]">
                            {owner.city || 'РФ'}
                          </div>
                          <div className="text-[11px] text-[var(--text-tertiary)] font-mono mt-0.5">
                            ИНН: {owner.inn || '—'}
                          </div>
                        </td>

                        {/* 4. Надёжность */}
                        <td className="py-2.5 px-3 whitespace-nowrap text-xs">
                          {hasClaims ? (
                            <Badge variant="danger" withDot>Претензии ({owner.claims_count})</Badge>
                          ) : (
                            <Badge variant="neutral" withDot>Надёжный</Badge>
                          )}
                          <div className="text-[11px] text-[var(--text-tertiary)] mt-1 flex items-center gap-2">
                            <span className="font-medium text-[var(--text-secondary)] flex items-center gap-0.5">
                              <Star className="w-3 h-3 text-amber-500 fill-amber-500 shrink-0" />
                              {owner.rating.toFixed(1)}
                            </span>
                            <span>•</span>
                            <span className="font-medium text-[var(--text-secondary)] flex items-center gap-0.5">
                              <ThumbsUp className="w-3 h-3 text-zinc-400 shrink-0" />
                              {owner.recommendations_count}
                            </span>
                          </div>
                        </td>

                        {/* 5. Логист */}
                        <td className="py-2.5 px-3 whitespace-nowrap text-xs text-[var(--text-primary)]">
                          {contacts.length === 0 ? (
                            <span className="text-[var(--text-tertiary)]">—</span>
                          ) : (
                            <div className="flex items-center gap-1.5">
                              <span className="font-medium">{contacts[0].name}</span>
                              {contacts.length > 1 && (
                                <span
                                  className="text-[10px] text-[var(--text-tertiary)] bg-[var(--bg-elevated)] px-1.5 py-0.5 rounded-full cursor-help font-mono border border-[var(--border-subtle)]"
                                  title={contacts.slice(1).map((c) => `${c.name}: ${c.phone || c.email || ''}`).join('\n')}
                                >
                                  +{contacts.length - 1}
                                </span>
                              )}
                            </div>
                          )}
                        </td>

                        {/* 6. Телефон с быстрым копированием */}
                        <td className="py-2.5 px-3 whitespace-nowrap text-xs">
                          {contacts.length > 0 && contacts[0].phone ? (
                            <button
                              type="button"
                              onClick={(e) => handleCopyPhone(contacts[0].phone, e)}
                              className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)] text-[var(--text-primary)] font-mono text-xs border border-[var(--border-subtle)] transition-colors cursor-pointer group"
                              title="Нажмите, чтобы скопировать телефон"
                            >
                              {copiedPhone === contacts[0].phone ? (
                                <Check className="w-3.5 h-3.5 text-emerald-500 shrink-0" />
                              ) : (
                                <Copy className="w-3.5 h-3.5 text-[var(--text-tertiary)] group-hover:text-[var(--text-primary)] shrink-0" />
                              )}
                              <span>{contacts[0].phone}</span>
                            </button>
                          ) : (
                            <span className="text-[var(--text-tertiary)]">—</span>
                          )}
                        </td>

                        {/* 7. Обновлено */}
                        <td className="py-2.5 px-3 text-center text-[var(--text-tertiary)] font-mono text-xs whitespace-nowrap">
                          {owner.updated_at ? owner.updated_at.slice(0, 16).replace('T', ' ') : '—'}
                        </td>

                        {/* 8. Действия */}
                        <td className="py-2.5 px-3 text-right whitespace-nowrap">
                          <div className="flex items-center justify-end gap-1.5">
                            {/* Тумблер отслеживания */}
                            <button
                              onClick={() => handleToggleTracking(owner.ati_id, isTracked)}
                              className={`text-xs px-2.5 py-1 rounded-full font-medium whitespace-nowrap shrink-0 transition-colors flex items-center gap-1.5 cursor-pointer ${
                                isTracked
                                  ? 'bg-emerald-500/10 text-emerald-600 dark:text-emerald-400 border border-emerald-500/20'
                                  : 'bg-[var(--bg-canvas)] text-[var(--text-tertiary)] border border-[var(--border-subtle)] hover:text-[var(--text-primary)]'
                              }`}
                              title={isTracked ? 'Слежение активно (опрос каждые 5 мин)' : 'Включить слежение'}
                            >
                              <Radio className={`w-3.5 h-3.5 shrink-0 ${isTracked ? 'text-emerald-500 animate-pulse' : 'opacity-60'}`} />
                              <span>{isTracked ? 'В слежении' : 'Следить'}</span>
                            </button>

                            {/* Фильтр по грузам фирмы */}
                            <button
                              onClick={() =>
                                setSelectedFirmFilter((prev) => (prev === owner.name ? null : owner.name))
                              }
                              className={`text-xs px-2.5 py-1 rounded-full font-medium whitespace-nowrap shrink-0 transition-colors flex items-center gap-1.5 cursor-pointer ${
                                isSelected
                                  ? 'bg-zinc-100 text-zinc-950 dark:bg-zinc-200 dark:text-zinc-950 font-semibold shadow-xs'
                                  : 'bg-[var(--bg-canvas)] text-[var(--text-secondary)] border border-[var(--border-subtle)] hover:text-[var(--text-primary)]'
                              }`}
                              title="Показать все грузы этой компании в оперативной ленте"
                            >
                              <Truck className="w-3.5 h-3.5 opacity-80" />
                              <span>Грузы</span>
                            </button>

                            {/* Сравнение */}
                            <Button
                              variant="pill"
                              size="sm"
                              onClick={() => handleOpenCompare(owner)}
                              className="h-7 text-xs font-medium"
                              title="Сравнить с актуальными данными в ATI.SU"
                            >
                              <Scale className="w-3.5 h-3.5 opacity-80" />
                              <span>Сравнить</span>
                            </Button>

                            {/* Удаление */}
                            <button
                              onClick={() => handleDeleteOwner(owner.ati_id, owner.name)}
                              className="p-1 rounded-full text-[var(--text-tertiary)] hover:text-red-500 hover:bg-red-500/10 transition-colors cursor-pointer shrink-0"
                              title="Удалить из базы"
                            >
                              <Trash2 className="w-3.5 h-3.5" />
                            </button>
                          </div>
                        </td>
                      </tr>
                    );
                  })
                )}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* 2. НИЖНЯЯ СЕКЦИЯ: Оперативная лента изменений и новых заявок отслеживаемых фирм */}
      <div className="flex-1 flex flex-col min-h-0 bg-[var(--bg-surface)] overflow-hidden">
        {/* Заголовочная панель ленты */}
        <div className="px-5 py-3 border-b border-[var(--border-subtle)] bg-[var(--bg-surface)] flex items-center justify-between gap-4 shrink-0 shadow-xs">
          <div className="flex items-center gap-2.5">
            <Radio className="w-4 h-4 text-[var(--text-primary)]" />
            <h2 className="text-sm font-semibold text-[var(--text-primary)]">
              Радар отслеживаемых фирм
            </h2>
            <Badge variant="neutral">
              В слежении: {trackedCount}
            </Badge>
          </div>

          <div className="flex items-center gap-2">
            <Button
              variant={isFullscreenFeed ? "primary" : "pill"}
              size="sm"
              onClick={() => setIsFullscreenFeed(!isFullscreenFeed)}
              className="text-xs gap-1.5 h-8 font-medium"
              title={isFullscreenFeed ? "Показать таблицу предприятий" : "Скрыть таблицу и развернуть ленту"}
            >
              {isFullscreenFeed ? <Minimize2 className="w-3.5 h-3.5" /> : <Maximize2 className="w-3.5 h-3.5" />}
              <span>{isFullscreenFeed ? 'Показать базу' : 'Развернуть ленту'}</span>
            </Button>

            <Button
              variant="pill"
              size="sm"
              onClick={handlePollRadar}
              disabled={isPolling}
              className="text-xs gap-1.5 h-8 font-medium"
            >
              <RefreshCw className={`w-3.5 h-3.5 opacity-80 ${isPolling ? 'animate-spin' : ''}`} />
              <span>Проверить сейчас</span>
            </Button>

            <Button
              variant="ghost"
              size="sm"
              onClick={handleClearFeed}
              className="text-xs gap-1.5 h-8 text-[var(--text-tertiary)] hover:text-red-500"
            >
              <Trash2 className="w-3.5 h-3.5" />
              <span>Очистить</span>
            </Button>
          </div>
        </div>

        {/* 2-строчная компактная панель фильтрации ленты */}
        <div className="px-5 py-2.5 bg-[var(--bg-surface)] border-b border-[var(--border-subtle)] shrink-0 text-xs space-y-2">
          {/* Строка 1: Погрузка (+км) • Ставка (от/до) • ₽/км (от/до) • Дистанция */}
          <div className="flex items-center gap-3 flex-wrap">
            {/* Погрузка */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <Navigation className="w-3.5 h-3.5 opacity-70 shrink-0" /> Откуда:
              </span>
              <Input
                value={filterCityFrom}
                onChange={(e) => setFilterCityFrom(e.target.value)}
                placeholder="Город или регион"
                className="h-7 w-36 text-xs"
              />
              <Input
                value={filterRadiusFrom}
                onChange={(e) => setFilterRadiusFrom(e.target.value)}
                placeholder="+км"
                className="h-7 w-12 text-xs text-center"
              />
            </div>

            {/* Ставка ₽ */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <Coins className="w-3.5 h-3.5 opacity-70 shrink-0" /> Ставка (₽):
              </span>
              <Input
                value={filterRateFrom}
                onChange={(e) => setFilterRateFrom(e.target.value)}
                placeholder="от"
                className="h-7 w-16 text-xs"
              />
              <span className="text-[var(--text-tertiary)]">-</span>
              <Input
                value={filterRateTo}
                onChange={(e) => setFilterRateTo(e.target.value)}
                placeholder="до"
                className="h-7 w-16 text-xs"
              />
            </div>

            {/* ₽/км */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <TrendingUp className="w-3.5 h-3.5 opacity-70 shrink-0" /> ₽/км:
              </span>
              <Input
                value={filterKmFrom}
                onChange={(e) => setFilterKmFrom(e.target.value)}
                placeholder="от"
                className="h-7 w-14 text-xs"
              />
              <span className="text-[var(--text-tertiary)]">-</span>
              <Input
                value={filterKmTo}
                onChange={(e) => setFilterKmTo(e.target.value)}
                placeholder="до"
                className="h-7 w-14 text-xs"
              />
            </div>

            {/* Дистанция */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                Дистанция:
              </span>
              <Input
                value={filterDistTo}
                onChange={(e) => setFilterDistTo(e.target.value)}
                placeholder="до км"
                className="h-7 w-18 text-xs"
              />
            </div>
          </div>

          {/* Строка 2: Выгрузка (+км) • Кузов • Вес • Объём • Уведомлять • Счётчик • Сброс */}
          <div className="flex items-center gap-3 flex-wrap">
            {/* Выгрузка */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <MapPin className="w-3.5 h-3.5 opacity-70 shrink-0" /> Куда:
              </span>
              <Input
                value={filterCityTo}
                onChange={(e) => setFilterCityTo(e.target.value)}
                placeholder="Город или регион"
                className="h-7 w-36 text-xs"
              />
              <Input
                value={filterRadiusTo}
                onChange={(e) => setFilterRadiusTo(e.target.value)}
                placeholder="+км"
                className="h-7 w-12 text-xs text-center"
              />
            </div>

            {/* Кузов */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <Truck className="w-3.5 h-3.5 opacity-70 shrink-0" /> Кузов:
              </span>
              <select
                value={filterCarType}
                onChange={(e) => setFilterCarType(e.target.value)}
                className="ds-input py-1 text-xs cursor-pointer"
              >
                {CAR_BODY_TYPES.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </select>
            </div>

            {/* Вес, т */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                Вес, т:
              </span>
              <Input
                value={filterWeightFrom}
                onChange={(e) => setFilterWeightFrom(e.target.value)}
                placeholder="от"
                className="h-7 w-12 text-xs text-center"
              />
              <span className="text-[var(--text-tertiary)]">-</span>
              <Input
                value={filterWeightTo}
                onChange={(e) => setFilterWeightTo(e.target.value)}
                placeholder="до"
                className="h-7 w-12 text-xs text-center"
              />
            </div>

            {/* Объём, м³ */}
            <div className="flex items-center gap-1.5">
              <span className="font-medium text-[var(--text-secondary)] text-[11px] whitespace-nowrap flex items-center gap-1">
                <Box className="w-3.5 h-3.5 opacity-70 shrink-0" /> Объём, м³:
              </span>
              <Input
                value={filterVolumeFrom}
                onChange={(e) => setFilterVolumeFrom(e.target.value)}
                placeholder="от"
                className="h-7 w-12 text-xs text-center"
              />
              <span className="text-[var(--text-tertiary)]">-</span>
              <Input
                value={filterVolumeTo}
                onChange={(e) => setFilterVolumeTo(e.target.value)}
                placeholder="до"
                className="h-7 w-12 text-xs text-center"
              />
            </div>

            {/* Чекбокс уведомлять */}
            <label className="flex items-center gap-1.5 cursor-pointer select-none text-[11px] font-medium text-[var(--text-secondary)]">
              <input
                type="checkbox"
                checked={notifyFiltered}
                onChange={(e) => setNotifyFiltered(e.target.checked)}
                className="w-3.5 h-3.5 rounded-sm border-[var(--border-subtle)] text-zinc-900 focus:ring-0 cursor-pointer"
              />
              <span className="flex items-center gap-1">
                <Bell className="w-3 h-3 opacity-70" /> Уведомлять
              </span>
            </label>

            {/* Активный чип фирмы */}
            {selectedFirmFilter && (
              <div className="flex items-center gap-1.5 bg-[var(--bg-elevated)] text-[var(--text-primary)] px-2.5 py-0.5 rounded-full text-xs border border-[var(--border-subtle)] font-medium">
                <span>Фирма: <b>{selectedFirmFilter}</b></span>
                <button
                  onClick={() => setSelectedFirmFilter(null)}
                  className="hover:text-red-500 font-bold ml-0.5 cursor-pointer flex items-center"
                >
                  <X className="w-3 h-3" />
                </button>
              </div>
            )}

            <div className="ml-auto flex items-center gap-2">
              <Badge variant="neutral">
                Показано: {filteredEvents.length} из {events.length}
              </Badge>
              <button
                onClick={handleResetFilters}
                className="text-xs text-[var(--text-tertiary)] hover:text-[var(--text-primary)] font-medium px-2 py-1 rounded-full hover:bg-[var(--bg-elevated)] transition-colors cursor-pointer flex items-center gap-1"
              >
                <RotateCcw className="w-3 h-3" />
                <span>Сбросить</span>
              </button>
            </div>
          </div>
        </div>

        {/* Список карточек оперативной ленты */}
        <div className="flex-1 overflow-auto p-4 space-y-2.5">
          {filteredEvents.length === 0 ? (
            <div className="h-full flex items-center justify-center">
              <EmptyState
                icon={Radio}
                title={events.length === 0 ? 'Событий радара пока нет' : 'Нет заявок по фильтру'}
                description={
                  events.length === 0
                    ? 'Радар непрерывно сканирует биллинговые изменения отслеживаемых заказчиков'
                    : 'Попробуйте смягчить фильтр по ставке, кузову или городам'
                }
                actionLabel={events.length > 0 ? 'Сбросить фильтры' : 'Проверить сейчас'}
                onAction={events.length > 0 ? handleResetFilters : handlePollRadar}
              />
            </div>
          ) : (
            filteredEvents.map((evt) => (
              <OwnerRadarCard
                key={evt.id}
                event={evt}
                isExpanded={Boolean(expandedCards[evt.id])}
                copiedId={copiedId}
                onToggleExpand={toggleCardExpanded}
                onCopy={handleCopy}
                onClone={onCloneLoad ? handleCloneRadarEvent : undefined}
              />
            ))
          )}
        </div>
      </div>

      {/* Модальное окно сравнения контрагента с биржей ATI.SU */}
      <CompareOwnerModal
        isOpen={compareModalOpen}
        onClose={() => setCompareModalOpen(false)}
        owner={comparingOwner}
        isComparing={isComparing}
        diffs={compareDiffs}
      />

      {/* Модальное окно добавления заказчика */}
      <AddOwnerModal
        isOpen={addModalOpen}
        onClose={() => setAddModalOpen(false)}
        onSave={handleSaveNewOwner}
      />
    </div>
  );
};
