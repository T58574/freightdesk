import React, { useState, useEffect } from 'react';
import { api } from '../../lib/api';
import type { ATIOrder, Driver, Vehicle, ClonedLoadLink } from '../../types';
import { Sheet } from '../ui/Sheet';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import {
  Copy,
  FileText,
  MapPin,
  DollarSign,
  UserCheck,
  ExternalLink,
  Phone,
  AlertTriangle,
  Building2,
  Calendar,
  Clock,
  Globe,
  Lock,
  TrendingUp,
  Check,
} from 'lucide-react';
import { MiniMap } from './MiniMap';
import { formatSmartDateTime } from '../../lib/dateUtils';

export interface OrderDetailsSheetProps {
  order: ATIOrder | null;
  onClose: () => void;
  onGenerateDoc: (order: ATIOrder) => void;
  onStealthClone: (order: ATIOrder) => void;
  onViewResponses?: (order: ATIOrder) => void;
  drivers: Driver[];
  vehicles: Vehicle[];
}

export const OrderDetailsSheet: React.FC<OrderDetailsSheetProps> = ({
  order,
  onClose,
  onGenerateDoc,
  onStealthClone,
  onViewResponses,
  drivers,
  vehicles,
}) => {
  const [link, setLink] = useState<ClonedLoadLink | null>(null);

  useEffect(() => {
    if (!order) {
      setLink(null);
      return;
    }
    // Проверяем наличие связки с донором
    const fetchLink = async () => {
      try {
        const res = await api.getDeskLinks();
        if (res.success && res.links) {
          const found = res.links.find(
            (l: ClonedLoadLink) => l.our_load_id === order.id || l.our_load_number === order.order_number
          );
          setLink(found || null);
        }
      } catch {
        // fallback
      }
    };
    void fetchLink();
  }, [order]);

  const [analytics, setAnalytics] = useState<any>(null);
  const [internalNote, setInternalNote] = useState<string>('');
  const [isSavingNote, setIsSavingNote] = useState<boolean>(false);
  const [noteSaved, setNoteSaved] = useState<boolean>(false);

  useEffect(() => {
    if (!order) {
      setInternalNote('');
      return;
    }
    const loadNote = async () => {
      try {
        const res = await api.getDeskQuickNotes(order.id);
        if (res.success && res.notes) {
          setInternalNote(res.notes);
        }
      } catch {
        // fallback
      }
    };
    void loadNote();
  }, [order]);

  const handleSaveInternalNote = async () => {
    if (!order) return;
    setIsSavingNote(true);
    try {
      await api.saveDeskQuickNotes(order.id, internalNote, 'В работе');
      setNoteSaved(true);
      setTimeout(() => setNoteSaved(false), 2000);
    } catch {
      // quiet
    } finally {
      setIsSavingNote(false);
    }
  };

  useEffect(() => {
    if (!order || !order.distance_km) {
      setAnalytics(null);
      return;
    }
    const fetchAnalytics = async () => {
      try {
        const res = await api.getRouteAnalytics({
          distance: order.distance_km,
          rate: order.rate_nds || order.rate_nonds,
        });
        if (res.success && res.analytics) {
          setAnalytics(res.analytics);
        }
      } catch {
        // fallback
      }
    };
    void fetchAnalytics();
  }, [order]);

  if (!order) return null;

  const assignedDriver = drivers.find((d) => d.id === order.driver_id);
  const assignedTractor = vehicles.find((v) => v.id === order.tractor_id);

  const dist = order.distance_km || 0;
  const platonRub = analytics?.platon_toll_rub ?? (dist > 0 ? Math.round(dist * 3.05 * 0.85) : 0);
  const fuelRub = analytics?.fuel_cost_rub ?? (dist > 0 ? Math.round(dist * 24.75) : 0);
  const travelHuman = analytics?.travel_time_human || (dist > 0 ? `~${Math.round(dist / 65)} ч` : '0 ч');

  const donorRate = link?.donor_rate_nds || order.donor_rate || order.rate_nds || 0;
  const ourRate = link?.our_rate || order.rate_nonds || (order.rate_nds ? Math.round(order.rate_nds * 0.85) : 0);
  const marginRub = link?.margin || order.margin_rub || (donorRate > ourRate ? donorRate - ourRate : 0);
  const marginPct = donorRate > 0 && marginRub > 0 ? Math.round((marginRub / donorRate) * 100) : 0;
  const ratePerKm = ourRate > 0 && dist > 0 ? Math.round(ourRate / dist) : 0;

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'new':
        return <Badge variant="warning">Новая заявка</Badge>;
      case 'assigned':
        return <Badge variant="amber">Водитель назначен</Badge>;
      case 'in_transit':
        return <Badge variant="success">В рейсе</Badge>;
      case 'closed':
        return <Badge variant="neutral">Завершен</Badge>;
      case 'canceled':
        return <Badge variant="danger">Срыв рейса</Badge>;
      default:
        return <Badge>{status}</Badge>;
    }
  };

  return (
    <Sheet
      isOpen={!!order}
      onClose={onClose}
      title={`Заявка ${order.order_number}`}
      subtitle={`ATI ID: ${order.ati_order_id}`}
    >
      <div className="space-y-4 text-xs text-[#181A1F] dark:text-[#EAECEF]">
        {/* Статус, даты публикации/изменения и быстрые действия */}
        <div className="p-3 rounded bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E2E4E8] dark:border-[#2E333D] space-y-2.5">
          <div className="flex items-center justify-between">
            <div>
              <p className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0]">Текущий статус рейса</p>
              <div className="mt-1 flex items-center gap-1.5 flex-wrap">
                {getStatusBadge(order.status)}
                {order.ati_order_id && (
                  <a
                    href={`https://ati.su/loads/${order.ati_order_id}`}
                    target="_blank"
                    rel="noreferrer"
                    className="text-[11px] text-[#D97706] dark:text-[#F59E0B] hover:underline flex items-center gap-1 font-mono"
                    title="Открыть груз на сайте ATI.SU"
                  >
                    <span>На бирже</span>
                    <ExternalLink className="w-3 h-3" />
                  </a>
                )}
              </div>
            </div>
            <div className="flex gap-2">
              {onViewResponses && (
                <Button
                  size="sm"
                  variant="outline"
                  onClick={() => onViewResponses(order)}
                  title="Отклики и встречные предложения перевозчиков"
                >
                  <UserCheck className="w-3.5 h-3.5" />
                  Отклики
                </Button>
              )}
              <Button
                size="sm"
                variant="outline"
                onClick={() => onStealthClone(order)}
                title="Клонировать рейс на биржу с автоматическим вычетом маржи"
              >
                <Copy className="w-3.5 h-3.5" />
                Клонировать
              </Button>
              <Button
                size="sm"
                variant="primary"
                onClick={() => onGenerateDoc(order)}
              >
                <FileText className="w-3.5 h-3.5" />
                Договор-заявка
              </Button>
            </div>
          </div>

          {/* Реальные даты публикации и изменения */}
          <div className="pt-2 border-t border-[#E2E4E8] dark:border-[#2E333D] flex items-center gap-2 flex-wrap text-[11px] font-mono">
            <span
              className="px-2 py-0.5 rounded bg-amber-500/10 text-amber-800 dark:text-amber-300 border border-amber-500/20 flex items-center gap-1"
              title={`Дата размещения заявки: ${order.created_at ? new Date(order.created_at).toLocaleString('ru-RU') : 'Не указана'}`}
            >
              <Calendar className="w-3 h-3 text-amber-600 dark:text-amber-400" />
              <span>Опубликовано: {formatSmartDateTime(order.created_at)}</span>
            </span>
            {order.updated_at && (
              <span
                className="px-2 py-0.5 rounded bg-blue-500/10 text-blue-700 dark:text-blue-300 border border-blue-500/20 flex items-center gap-1"
                title={`Дата изменения параметров: ${new Date(order.updated_at).toLocaleString('ru-RU')}`}
              >
                <Clock className="w-3 h-3 text-blue-500" />
                <span>Изменено: {formatSmartDateTime(order.updated_at)}</span>
              </span>
            )}
          </div>
        </div>

        {/* Превью статической Яндекс.Карты */}
        <MiniMap
          fromCity={order.route_from}
          toCity={order.route_to}
          distanceKm={dist}
          travelTime={travelHuman}
          className="w-full shadow-xs"
        />

        {/* Экспедиторская связка с донором (если есть) */}
        {link && (
          <div className="p-3.5 rounded bg-amber-500/10 border border-amber-500/25 space-y-2">
            <div className="flex items-center justify-between">
              <span className="font-semibold text-xs text-[#B45309] dark:text-[#F59E0B] flex items-center gap-1.5">
                <Building2 className="w-3.5 h-3.5" />
                Экспедиторская связка (Донор)
              </span>
              <span className="font-mono text-emerald-600 dark:text-emerald-400 font-bold text-xs">
                +{(link.margin || order.margin_rub || 0).toLocaleString('ru-RU')} ₽ маржа
              </span>
            </div>

            <div className="text-[11px] space-y-1 text-[#5A606D] dark:text-[#9DA4B0]">
              <div className="flex justify-between">
                <span>Фирма-донор:</span>
                <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">
                  {link.donor_firm_name || 'Не указана'}
                </span>
              </div>
              <div className="flex justify-between font-mono">
                <span>Груз донора:</span>
                <a
                  href={`https://ati.su/loads/${link.donor_load_id}`}
                  target="_blank"
                  rel="noreferrer"
                  className="text-[#D97706] dark:text-[#F59E0B] hover:underline flex items-center gap-1"
                >
                  <span>#{link.donor_load_number || link.donor_load_id}</span>
                  <ExternalLink className="w-2.5 h-2.5" />
                </a>
              </div>
              {link.donor_logist_name && (
                <div className="flex justify-between">
                  <span>Логист донора:</span>
                  <span className="text-[#181A1F] dark:text-[#EAECEF]">{link.donor_logist_name}</span>
                </div>
              )}
              {link.donor_logist_phone && (
                <div className="flex justify-between items-center">
                  <span>Телефон для связи:</span>
                  <a
                    href={`tel:${link.donor_logist_phone}`}
                    className="font-mono text-[#D97706] dark:text-[#F59E0B] font-semibold hover:underline flex items-center gap-1"
                  >
                    <Phone className="w-3 h-3" />
                    {link.donor_logist_phone}
                  </a>
                </div>
              )}
            </div>

            {link.donor_is_changed && (
              <div className="p-2 rounded bg-rose-50 dark:bg-rose-950/40 border border-rose-300 dark:border-rose-900 text-rose-700 dark:text-rose-400 text-xs flex items-center gap-1.5 font-medium">
                <AlertTriangle className="w-3.5 h-3.5 shrink-0" />
                <span>Донор изменил условия: {link.donor_change_notice}</span>
              </div>
            )}
          </div>
        )}

        {/* Маршрут и телеметрия */}
        <div className="p-3.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-3">
          <h4 className="text-xs font-semibold uppercase tracking-wider text-[#5A606D] dark:text-[#9DA4B0] flex items-center gap-1.5">
            <MapPin className="w-3.5 h-3.5 text-amber-500" />
            Маршрут перевозки
          </h4>

          <div className="space-y-2 pl-2 border-l-2 border-amber-500/50">
            <div>
              <p className="text-[10px] uppercase text-[#88909E] dark:text-[#636B78] font-mono">Пункт погрузки (Откуда):</p>
              <p className="font-semibold text-sm mt-0.5">{order.route_from}</p>
            </div>
            <div>
              <p className="text-[10px] uppercase text-[#88909E] dark:text-[#636B78] font-mono">Пункт выгрузки (Куда):</p>
              <p className="font-semibold text-sm mt-0.5">{order.route_to}</p>
            </div>
          </div>

          {/* Телеметрия: Расстояние, Время, Платон, Топливо */}
          <div className="pt-2 border-t border-[#E2E4E8] dark:border-[#2E333D] grid grid-cols-4 gap-2 text-[11px] font-mono">
            <div className="p-1.5 rounded bg-[#F4F5F6] dark:bg-[#16181B]">
              <span className="text-[9px] text-[#88909E] block">Дистанция</span>
              <strong className="text-xs">{dist} км</strong>
            </div>
            <div className="p-1.5 rounded bg-[#F4F5F6] dark:bg-[#16181B]" title="С учетом режима труда и отдыха ЕСТР">
              <span className="text-[9px] text-[#88909E] block">Время пути</span>
              <strong className="text-xs">{travelHuman}</strong>
            </div>
            <div className="p-1.5 rounded bg-[#F4F5F6] dark:bg-[#16181B]" title="Платон для 12т: 3.05 ₽/км (~85% федеральных трасс)">
              <span className="text-[9px] text-[#88909E] block">Платон (12т)</span>
              <strong className="text-xs text-amber-600">~{platonRub.toLocaleString('ru-RU')} ₽</strong>
            </div>
            <div className="p-1.5 rounded bg-[#F4F5F6] dark:bg-[#16181B]" title="Норма 33л/100км по 75 ₽/л: 24.75 ₽/км">
              <span className="text-[9px] text-[#88909E] block">Топливо (ДТ)</span>
              <strong className="text-xs text-emerald-600 dark:text-emerald-400">~{fuelRub.toLocaleString('ru-RU')} ₽</strong>
            </div>
          </div>
        </div>

        {/* Параметры груза */}
        <div className="p-3.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-2">
          <h4 className="text-xs font-semibold uppercase tracking-wider text-[#5A606D] dark:text-[#9DA4B0]">
            Характеристики груза
          </h4>
          <p className="font-medium text-[13px]">{order.cargo_info}</p>
        </div>

        {/* Крупные финансовые условия и маржа */}
        <div className="p-3.5 rounded-xl bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD5E1] dark:border-[#2E333D] space-y-3">
          <div className="flex items-center justify-between">
            <h4 className="text-xs font-bold uppercase tracking-wider text-[#475569] dark:text-[#94A3B8] flex items-center gap-1.5">
              <DollarSign className="w-4 h-4 text-emerald-500" />
              Финансовые условия рейса
            </h4>
            {marginRub > 0 && (
              <span className="px-2.5 py-0.5 rounded-md bg-emerald-500/15 border border-emerald-500/40 text-emerald-700 dark:text-emerald-300 font-mono font-bold text-xs">
                +{marginRub.toLocaleString('ru-RU')} ₽ (+{marginPct}%)
              </span>
            )}
          </div>

          <div className="grid grid-cols-2 gap-3 font-mono">
            {/* Ставка заказчика крупняком */}
            <div className="p-3 rounded-lg bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E2E8F0] dark:border-[#2E333D]">
              <span className="text-[10px] uppercase font-bold text-[#64748B] dark:text-[#94A3B8] block">
                Ставка заказчика (с НДС):
              </span>
              <span className="text-lg lg:text-xl font-black text-[#0F172A] dark:text-[#F8FAFC] tracking-tight block mt-0.5">
                {donorRate > 0
                  ? `${donorRate.toLocaleString('ru-RU')} ₽`
                  : order.rate_nds
                  ? `${order.rate_nds.toLocaleString('ru-RU')} ₽`
                  : 'По запросу'}
              </span>
            </div>

            {/* Наша ставка водителю крупняком */}
            <div className="p-3 rounded-lg bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E2E8F0] dark:border-[#2E333D]">
              <span className="text-[10px] uppercase font-bold text-[#64748B] dark:text-[#94A3B8] block">
                Наша ставка водителю:
              </span>
              <span className="text-lg lg:text-xl font-black text-amber-600 dark:text-amber-400 tracking-tight block mt-0.5">
                {ourRate > 0
                  ? `${ourRate.toLocaleString('ru-RU')} ₽`
                  : order.rate_nonds
                  ? `${order.rate_nonds.toLocaleString('ru-RU')} ₽`
                  : 'По запросу'}
              </span>
            </div>
          </div>

          {/* Акцентная плашка чистой маржи */}
          <div className="p-3 rounded-xl bg-emerald-500/15 dark:bg-emerald-500/20 border-2 border-emerald-500/50 flex items-center justify-between shadow-2xs">
            <div className="flex items-center gap-2.5">
              <div className="p-1.5 rounded-lg bg-emerald-500/20 text-emerald-700 dark:text-emerald-300">
                <TrendingUp className="w-5 h-5" />
              </div>
              <div>
                <span className="text-[10px] uppercase font-black text-emerald-800 dark:text-emerald-300 tracking-wider block">
                  Чистая маржа рейса
                </span>
                <span className="text-xl lg:text-2xl font-black font-mono text-emerald-700 dark:text-emerald-300 tracking-tight">
                  +{marginRub.toLocaleString('ru-RU')} ₽
                </span>
              </div>
            </div>
            <div className="text-right font-mono">
              <div className="text-sm font-black text-emerald-700 dark:text-emerald-300">
                +{marginPct}% рентабельность
              </div>
              <div className="text-[11px] text-emerald-800/80 dark:text-emerald-300/80 font-medium">
                ~{ratePerKm} ₽/км
              </div>
            </div>
          </div>
        </div>

        {/* Разделенные комментарии: Внешнее примечание (биржа) и Внутренний комментарий (конфиденциально) */}
        <div className="space-y-3">
          {/* 1. ВНЕШНЕЕ ПРИМЕЧАНИЕ (БИРЖА ATI.SU) */}
          <div className="p-3.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-1.5">
            <div className="flex items-center justify-between">
              <h4 className="text-xs font-bold uppercase tracking-wider text-blue-700 dark:text-blue-400 flex items-center gap-1.5">
                <Globe className="w-3.5 h-3.5 text-blue-500" />
                Внешнее примечание (биржа ATI.SU)
              </h4>
              <button
                type="button"
                onClick={() => {
                  if (order.cargo_info) {
                    void navigator.clipboard.writeText(order.cargo_info);
                  }
                }}
                className="text-[10px] text-[#88909E] dark:text-[#636B78] hover:text-[#181A1F] dark:hover:text-[#EAECEF] flex items-center gap-1 cursor-pointer"
                title="Скопировать внешнее примечание"
              >
                <Copy className="w-3 h-3" />
                <span>Копировать</span>
              </button>
            </div>
            <p className="text-[10px] text-[#88909E] dark:text-[#636B78]">
              Публичный текст, который отображается в карточке груза для всех перевозчиков биржи.
            </p>
            <div className="p-2.5 rounded bg-white dark:bg-[#16181B] border border-[#E5E7EB] dark:border-[#2E333D] text-[12px] font-mono leading-relaxed text-[#181A1F] dark:text-[#EAECEF]">
              {order.cargo_info || 'ТНП, упаковка паллеты, стандартные условия погрузки/выгрузки'}
            </div>
          </div>

          {/* 2. ВНУТРЕННИЙ КОММЕНТАРИЙ (КОНФИДЕНЦИАЛЬНО ДЛЯ ЛОГИСТОВ) */}
          <div className="p-3.5 rounded bg-amber-500/5 dark:bg-amber-500/10 border border-amber-500/25 space-y-2">
            <div className="flex items-center justify-between">
              <h4 className="text-xs font-bold uppercase tracking-wider text-amber-800 dark:text-amber-300 flex items-center gap-1.5">
                <Lock className="w-3.5 h-3.5 text-amber-600 dark:text-amber-400" />
                Внутренний комментарий (конфиденциально)
              </h4>
              {noteSaved && (
                <span className="text-[10px] text-emerald-600 dark:text-emerald-400 font-bold flex items-center gap-1">
                  <Check className="w-3 h-3" /> Сохранено
                </span>
              )}
            </div>
            <p className="text-[10px] text-amber-800/80 dark:text-amber-300/80">
              Видно только сотрудникам нашей компании. Автоматически синхронизируется с ATI.SU (PUT /v1.0/loads/id/comments).
            </p>
            <textarea
              rows={3}
              value={internalNote}
              onChange={(e) => setInternalNote(e.target.value)}
              placeholder="Телефон водителя, скрытые договоренности, детали торга, особенности заказчика..."
              className="w-full p-2.5 bg-white dark:bg-[#16181B] border border-amber-500/30 text-[#181A1F] dark:text-[#EAECEF] rounded-lg text-xs resize-none focus:outline-none focus:ring-1 focus:ring-amber-500 focus:border-amber-500 font-mono"
            />
            <div className="flex justify-end">
              <Button
                size="sm"
                variant="outline"
                disabled={isSavingNote}
                onClick={handleSaveInternalNote}
                className="h-7 text-xs border-amber-500/30 text-amber-800 dark:text-amber-300 hover:bg-amber-500/10"
              >
                {isSavingNote ? 'Сохранение...' : 'Сохранить комментарий'}
              </Button>
            </div>
          </div>
        </div>

        {/* Назначенный исполнитель */}
        <div className="p-3.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-2">
          <h4 className="text-xs font-semibold uppercase tracking-wider text-[#5A606D] dark:text-[#9DA4B0] flex items-center gap-1.5">
            <UserCheck className="w-3.5 h-3.5 text-amber-500" />
            Назначенный водитель и транспорт
          </h4>

          {assignedDriver ? (
            <div className="space-y-1">
              <p className="font-semibold text-sm">{assignedDriver.full_name}</p>
              <p className="text-[#5A606D] dark:text-[#9DA4B0] font-mono">Тел: {assignedDriver.phone}</p>
              {assignedTractor && (
                <p className="text-[#5A606D] dark:text-[#9DA4B0] font-mono">
                  Тягач: {assignedTractor.make_model} ({assignedTractor.plate_number})
                </p>
              )}
            </div>
          ) : (
            <p className="text-[#88909E] dark:text-[#636B78] italic">
              Водитель еще не назначен на этот рейс. Нажмите «Договор-заявка», чтобы привязать исполнителя.
            </p>
          )}
        </div>

        {/* Заказчик / Грузовладелец */}
        <div className="p-3.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-1">
          <h4 className="text-xs font-semibold uppercase tracking-wider text-[#5A606D] dark:text-[#9DA4B0]">
            Данные заказчика
          </h4>
          <p className="font-medium text-[13px]">{order.shipper_info}</p>
        </div>
      </div>
    </Sheet>
  );
};
