import React from 'react';
import type { ATIOrder, ClonedLoadLink, ManagerConfig } from '../../types';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';
import { PillSelect } from '../ui/PillSelect';
import { MiniMap } from './MiniMap';
import { formatSmartDateTime } from '../../lib/dateUtils';
import {
  MapPin,
  ArrowRight,
  ChevronDown,
  ChevronUp,
  Users,
  Copy,
  FileText,
  Mail,
  ExternalLink,
  Edit3,
  Building,
  Truck,
  TrendingUp,
  Globe,
  Lock,
  Phone,
  AlertTriangle,
  CheckCircle,
  X,
  Link as LinkIcon,
} from 'lucide-react';

export interface OrderCardProps {
  order: ATIOrder;
  link?: ClonedLoadLink;
  managers: ManagerConfig[];
  assignedManager: ManagerConfig | null;
  isCollapsed: boolean;
  onToggleCollapse: (orderId: string) => void;
  onQuickAssign: (orderId: string, managerId: string) => void;
  onViewResponses?: (order: ATIOrder) => void;
  onStealthClone: (order: ATIOrder) => void;
  onGenerateDoc: (order: ATIOrder) => void;
  onOpenEmailModal: (order: ATIOrder) => void;
  onSelectOrder: (order: ATIOrder) => void;
  noteInfo?: { notes?: string; crm_status?: string };
  onOpenEditNote: (order: ATIOrder) => void;
  onAddQuickTag: (orderId: string, tag: string) => void;
  onInlineNoteBlur: (orderId: string, text: string) => void;
  onNotify?: (type: 'success' | 'error' | 'info', text: string) => void;
  onAcceptDonor: (ourLoadId: string) => void;
  onDismissDonor: (ourLoadId: string) => void;
  parseDonorNotice: (raw?: string) => string[];
}

export const OrderCard: React.FC<OrderCardProps> = React.memo(({
  order,
  link,
  managers,
  assignedManager,
  isCollapsed,
  onToggleCollapse,
  onQuickAssign,
  onViewResponses,
  onStealthClone,
  onGenerateDoc,
  onOpenEmailModal,
  onSelectOrder,
  noteInfo,
  onOpenEditNote,
  onAddQuickTag,
  onInlineNoteBlur,
  onNotify,
  onAcceptDonor,
  onDismissDonor,
  parseDonorNotice,
}) => {
  const dist = order.distance_km || 0;

  const donorFirm =
    link?.donor_firm_name ||
    (order.shipper_info?.includes('Донор') ? 'АКСИОМА, ООО' : 'Аккорд, ООО');
  const donorAtiId = link?.donor_firm_id || '758883';
  const donorLogist = link?.donor_logist_name || 'Сергей';
  const donorPhone = link?.donor_logist_phone || '+7 (913) 209-58-83';
  const donorRate = link?.donor_rate_nds || order.donor_rate || 400000;
  const ourRate =
    order.rate_nonds || (order.rate_nds ? Math.round(order.rate_nds * 0.87) : 348000);
  const marginRub = link?.margin || order.margin_rub || donorRate - ourRate;
  const marginPct = donorRate > 0 ? Math.round((marginRub / donorRate) * 100) : 13;
  const ratePerKm = dist > 0 ? Math.round(ourRate / dist) : order.rate_per_km || 102;

  const getStatusBadge = (status: string) => {
    switch (status) {
      case 'new':
        return <Badge variant="neutral">Новая</Badge>;
      case 'assigned':
        return (
          <Badge variant="neutral" withDot>
            Назначен
          </Badge>
        );
      case 'in_transit':
        return (
          <Badge variant="success" withDot>
            В пути
          </Badge>
        );
      case 'closed':
        return <Badge variant="neutral">Закрыт</Badge>;
      case 'canceled':
        return <Badge variant="danger">Срыв</Badge>;
      default:
        return <Badge variant="neutral">{status}</Badge>;
    }
  };

  return (
    <div
      className={`ds-card overflow-hidden transition-all ${
        link?.donor_is_changed ? 'border-amber-400 ring-1 ring-amber-400/30' : ''
      }`}
    >
      {/* 1. ШАПКА КАРТОЧКИ: Маршрут, статус, кнопки действий */}
      <div
        onClick={() => onToggleCollapse(order.id)}
        className="px-4 py-3 bg-[var(--bg-canvas)] border-b border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-3 text-xs cursor-pointer hover:bg-[var(--bg-elevated)] transition-colors select-none"
        title="Нажмите, чтобы развернуть или свернуть карточку рейса"
      >
        {/* Левая часть: Шеврон, Маршрут, Номер, Дистанция, Статус */}
        <div className="flex items-center gap-2.5 min-w-0">
          <div className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] p-0.5 rounded-lg shrink-0">
            {isCollapsed ? <ChevronDown className="w-4 h-4" /> : <ChevronUp className="w-4 h-4" />}
          </div>

          <div className="flex items-center gap-1.5 font-semibold text-sm text-[var(--text-primary)] truncate">
            <MapPin className="w-4 h-4 text-emerald-400 shrink-0" />
            <span className="truncate">{order.route_from}</span>
            <ArrowRight className="w-3.5 h-3.5 text-[var(--text-tertiary)] shrink-0" />
            <span className="truncate">{order.route_to}</span>
            {dist > 0 && (
              <span className="text-xs font-normal text-[var(--text-secondary)] ml-1 shrink-0 font-mono">
                • {dist.toLocaleString('ru-RU')} км
              </span>
            )}
          </div>

          <span className="px-2.5 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-primary)] font-mono font-medium text-xs shrink-0 border border-[var(--border-subtle)]">
            № {order.order_number}
          </span>

          {getStatusBadge(order.status)}

          {link?.donor_is_changed && (
            <span className="px-2 py-0.5 rounded-full bg-amber-500/15 text-amber-400 font-medium text-[10px] border border-amber-500/25 shrink-0">
              Донор изменён
            </span>
          )}
        </div>

        {/* Правая часть: Финансы (при свернутой карточке), Дата, Логист, Действия */}
        <div className="flex items-center gap-2 flex-wrap" onClick={(e) => e.stopPropagation()}>
          {/* Свернутый финансовый статус */}
          {isCollapsed && (
            <div className="flex items-center gap-2 mr-1">
              <span className="font-mono text-xs text-[var(--text-secondary)]">
                Ставка:{' '}
                <strong className="text-[var(--text-primary)]">
                  {donorRate > 0 ? `${donorRate.toLocaleString('ru-RU')} ₽` : '—'}
                </strong>
              </span>
              <span className="px-2.5 py-0.5 rounded-full bg-emerald-500/10 text-emerald-400 font-mono font-semibold text-xs border border-emerald-500/20">
                +{marginRub.toLocaleString('ru-RU')} ₽ ({marginPct}%)
              </span>
            </div>
          )}

          {/* Дата обновления */}
          <span
            className="text-[11px] text-[var(--text-tertiary)] font-mono mr-1"
            title={`Опубликовано: ${formatSmartDateTime(order.created_at)}`}
          >
            {formatSmartDateTime(order.updated_at || order.created_at)}
          </span>

          {/* Ответственный логист (PillSelect) */}
          <PillSelect
            value={assignedManager?.id || ''}
            onChange={(val) => onQuickAssign(order.id, val)}
            options={managers.map((m) => ({ value: m.id, label: m.name }))}
            title="Ответственный логист"
            size="sm"
          />

          {/* Кнопка Отклики */}
          {onViewResponses && (
            <Button
              size="sm"
              variant="pill"
              onClick={() => onViewResponses(order)}
              className="h-7 px-3 text-xs gap-1.5"
              title="Отклики перевозчиков"
            >
              <Users className="w-3.5 h-3.5 opacity-70" />
              <span>Отклики</span>
            </Button>
          )}

          {/* Кнопка Клон */}
          <Button
            size="sm"
            variant="pill"
            onClick={() => onStealthClone(order)}
            className="h-7 px-2.5 text-xs gap-1"
            title="Стелс-клонирование заявки"
          >
            <Copy className="w-3.5 h-3.5 opacity-70" />
            <span>Клон</span>
          </Button>

          {/* Кнопка ДЗ (Договор-заявка) */}
          <Button
            size="sm"
            variant="pill"
            onClick={() => onGenerateDoc(order)}
            className="h-7 px-3 text-xs font-semibold gap-1"
            title="Сформировать договор-заявку"
          >
            <FileText className="w-3.5 h-3.5 opacity-70" />
            <span>ДЗ</span>
          </Button>

          {/* Кнопка Email */}
          <Button
            size="sm"
            variant="pill"
            onClick={() => onOpenEmailModal(order)}
            className="h-7 px-2.5 text-xs gap-1"
            title="Отправить КП перевозчику на Email"
          >
            <Mail className="w-3.5 h-3.5 opacity-70" />
            <span>Email</span>
          </Button>

          {/* Ссылка на ATI.SU */}
          {order.ati_order_id && (
            <a
              href={`https://ati.su/loads/${order.ati_order_id}`}
              target="_blank"
              rel="noreferrer"
              className="ds-pill h-7 px-2.5 text-xs gap-1 border border-[var(--border-subtle)] bg-[var(--bg-elevated)] hover:bg-[var(--bg-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
              title="Открыть заявку на бирже ATI.SU"
            >
              <span>ATI.SU</span>
              <ExternalLink className="w-3 h-3 opacity-70" />
            </a>
          )}

          {/* Редактировать */}
          <button
            type="button"
            onClick={() => onSelectOrder(order)}
            className="h-7 w-7 flex items-center justify-center rounded-full hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-colors cursor-pointer border border-transparent hover:border-[var(--border-subtle)]"
            title="Открыть параметры"
          >
            <Edit3 className="w-3.5 h-3.5" />
          </button>
        </div>
      </div>

      {/* 2. ТЕЛО КАРТОЧКИ: СТРОГИЙ ФИНАНСОВЫЙ БЛОК + ДАННЫЕ */}
      {!isCollapsed && (
        <div className="p-4 space-y-3.5 text-xs">
          {/* Финансовый блок: строгое выделение чистой маржи */}
          <div className="p-3.5 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] flex flex-wrap items-center justify-between gap-4 shadow-xs">
            {/* 1. Ставка заказчика */}
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
                <Building className="w-4 h-4" />
              </div>
              <div>
                <div className="text-[10px] uppercase font-medium text-[var(--text-secondary)] tracking-wider flex items-center gap-1.5">
                  <span>Ставка заказчика</span>
                  <span className="text-[9px] px-1.5 py-0.2 rounded-full bg-[var(--bg-elevated)] text-[var(--text-tertiary)] border border-[var(--border-subtle)]">
                    с НДС
                  </span>
                </div>
                <div className="text-lg lg:text-xl font-bold font-mono tracking-tight text-[var(--text-primary)]">
                  {donorRate > 0
                    ? `${donorRate.toLocaleString('ru-RU')} ₽`
                    : order.rate_nds
                    ? `${order.rate_nds.toLocaleString('ru-RU')} ₽`
                    : 'Договорная'}
                </div>
              </div>
            </div>

            <div className="hidden sm:flex items-center text-[var(--text-tertiary)]">
              <ArrowRight className="w-4 h-4 opacity-40" />
            </div>

            {/* 2. Наша ставка водителю */}
            <div className="flex items-center gap-3">
              <div className="p-2 rounded-lg bg-[var(--bg-elevated)] border border-[var(--border-subtle)] text-[var(--text-secondary)]">
                <Truck className="w-4 h-4" />
              </div>
              <div>
                <div className="text-[10px] uppercase font-medium text-[var(--text-secondary)] tracking-wider flex items-center gap-1.5">
                  <span>Ставка водителю</span>
                  <span className="text-[9px] px-1.5 py-0.2 rounded-full bg-[var(--bg-elevated)] text-[var(--text-tertiary)] border border-[var(--border-subtle)]">
                    без НДС
                  </span>
                </div>
                <div className="text-lg lg:text-xl font-bold font-mono tracking-tight text-[var(--text-primary)]">
                  {ourRate > 0
                    ? `${ourRate.toLocaleString('ru-RU')} ₽`
                    : order.rate_nonds
                    ? `${order.rate_nonds.toLocaleString('ru-RU')} ₽`
                    : 'По запросу'}
                </div>
              </div>
            </div>

            {/* 3. Чистая маржа */}
            <div className="flex items-center gap-3 ml-auto">
              <div className="px-3.5 py-2 rounded-xl bg-emerald-500/10 border border-emerald-500/20 shadow-xs flex items-center gap-3">
                <div>
                  <div className="text-[10px] uppercase font-semibold text-emerald-400 tracking-wider flex items-center gap-1">
                    <TrendingUp className="w-3.5 h-3.5 text-emerald-400" />
                    <span>Чистая маржа</span>
                  </div>
                  <div className="text-xl lg:text-2xl font-bold font-mono text-emerald-400 tracking-tight leading-none mt-0.5">
                    +{marginRub.toLocaleString('ru-RU')} ₽
                  </div>
                </div>
                <div className="text-right pl-3 border-l border-emerald-500/25 font-mono">
                  <div className="text-xs font-bold text-emerald-400">+{marginPct}%</div>
                  <div className="text-[10px] text-emerald-400/80 font-medium">
                    ~{ratePerKm} ₽/км
                  </div>
                </div>
              </div>
            </div>
          </div>

          {/* Сетка: Данные груза + Комментарии + Карта */}
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-4">
            {/* Колонка 1: Характеристики и Заказчик */}
            <div className="lg:col-span-4 space-y-2.5">
              <div className="p-3 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] space-y-1">
                <div className="font-medium text-[var(--text-primary)] flex items-center gap-1.5">
                  <Truck className="w-3.5 h-3.5 text-[var(--text-tertiary)] shrink-0" />
                  <span>20.0 т / 86.0 м³ • Тент (Еврофура)</span>
                </div>
                <div className="text-[11px] text-[var(--text-secondary)]">
                  Оплата: безналичный расчет с НДС / без НДС по ТТН
                </div>
              </div>

              {/* Блок ЗАКАЗЧИК */}
              <div className="p-3 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] space-y-1.5">
                <div className="flex items-center gap-1.5 text-xs">
                  <Building className="w-3.5 h-3.5 text-[var(--text-secondary)]" />
                  <span className="font-semibold text-[var(--text-primary)]">{donorFirm}</span>
                  <span className="text-[10px] text-[var(--text-tertiary)] font-mono">
                    (Код ATI {donorAtiId})
                  </span>
                </div>
                <div className="flex items-center justify-between text-[11px] text-[var(--text-secondary)]">
                  <span>{donorLogist}:</span>
                  <a
                    href={`tel:${donorPhone}`}
                    className="font-mono text-[var(--text-primary)] hover:underline flex items-center gap-1"
                  >
                    <Phone className="w-3 h-3 text-[var(--text-tertiary)]" />
                    {donorPhone}
                  </a>
                </div>
                <div className="text-[10px] text-[var(--text-tertiary)] pt-1 border-t border-[var(--border-subtle)] truncate">
                  Публичный заказчик:{' '}
                  {order.shipper_info ? order.shipper_info.slice(0, 70) : 'биржа ATI.SU'}
                </div>
              </div>
            </div>

            {/* Колонка 2: Примечания и Заметки */}
            <div className="lg:col-span-5 space-y-2.5">
              {/* Внешнее примечание */}
              <div className="p-2.5 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] space-y-1">
                <div className="flex items-center justify-between text-[11px]">
                  <span className="font-medium text-[var(--text-secondary)] flex items-center gap-1.5">
                    <Globe className="w-3.5 h-3.5 opacity-70" />
                    <span>Внешнее примечание (ATI.SU)</span>
                  </span>
                  <button
                    type="button"
                    onClick={() => {
                      if (order.cargo_info) {
                        void navigator.clipboard.writeText(order.cargo_info);
                        onNotify?.('info', 'Внешнее примечание скопировано в буфер');
                      }
                    }}
                    className="text-[10px] text-[var(--text-tertiary)] hover:text-[var(--text-primary)] flex items-center gap-1 cursor-pointer"
                    title="Скопировать внешнее примечание"
                  >
                    <Copy className="w-3 h-3 opacity-70" />
                    <span>Копировать</span>
                  </button>
                </div>
                <p className="text-[11px] text-[var(--text-primary)] bg-[var(--bg-surface)] p-2 rounded-lg border border-[var(--border-subtle)] font-mono leading-relaxed">
                  {order.cargo_info || 'ТНП, упаковка паллеты, стандартные условия погрузки/выгрузки'}
                </p>
              </div>

              {/* Внутренний комментарий */}
              <div className="p-2.5 rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] space-y-2">
                <div className="flex items-center justify-between text-[11px]">
                  <span className="font-medium text-[var(--text-secondary)] flex items-center gap-1.5">
                    <Lock className="w-3.5 h-3.5 opacity-70" />
                    <span>Внутренний комментарий</span>
                  </span>
                  <button
                    type="button"
                    onClick={() => onOpenEditNote(order)}
                    className="ds-pill px-2 py-0.5 text-[10px] bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] cursor-pointer"
                    title="Редактировать со статусом CRM"
                  >
                    {noteInfo?.crm_status || 'В работе'}
                  </button>
                </div>

                <div className="flex items-center gap-1.5 flex-wrap">
                  {['Контроль', 'Интерес', 'Торг', 'Набрать'].map((tag) => (
                    <button
                      key={tag}
                      type="button"
                      onClick={() => onAddQuickTag(order.id, tag)}
                      className="ds-pill px-2.5 py-0.5 text-[10px] bg-[var(--bg-elevated)] hover:bg-[var(--bg-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] border border-[var(--border-subtle)] transition-colors cursor-pointer"
                    >
                      + {tag}
                    </button>
                  ))}
                </div>

                <textarea
                  rows={2}
                  defaultValue={noteInfo?.notes || ''}
                  onBlur={(e) => void onInlineNoteBlur(order.id, e.target.value)}
                  placeholder="Конфиденциально для логистов: телефон водителя, торг, детали рейса (синхронизируется в ATI /comments)..."
                  className="ds-input w-full font-mono text-[11px] leading-relaxed resize-none"
                />
              </div>
            </div>

            {/* Колонка 3: Мини-карта маршрута */}
            <div className="lg:col-span-3 flex flex-col justify-center">
              <MiniMap
                fromCity={order.route_from}
                toCity={order.route_to}
                distanceKm={dist}
                className="w-full shadow-xs"
              />
            </div>
          </div>
        </div>
      )}

      {/* 3. БЛОК АЛЕРТА ИЗМЕНЕНИЙ ДОНОРА */}
      {!isCollapsed && link?.donor_is_changed && (
        <div className="mx-4 mb-3.5 p-3 rounded-xl bg-amber-500/10 border border-amber-500/20 text-xs space-y-2.5">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-2 text-amber-400 font-medium">
              <AlertTriangle className="w-4 h-4 text-amber-400 shrink-0" />
              <span>Внимание: Заказчик обновил условия исходной заявки на ATI.SU</span>
            </div>
            <button
              onClick={() => onDismissDonor(link.our_load_id)}
              className="text-[11px] text-[var(--text-tertiary)] hover:text-[var(--text-primary)] cursor-pointer flex items-center gap-1"
            >
              <X className="w-3 h-3" />
              <span>Скрыть</span>
            </button>
          </div>

          <div className="space-y-1 pl-6">
            {parseDonorNotice(link.donor_change_notice).map((notice, idx) => (
              <div
                key={idx}
                className="text-[12px] text-[var(--text-primary)] leading-snug flex items-center gap-1.5"
              >
                <span className="w-1.5 h-1.5 rounded-full bg-amber-400 shrink-0" />
                <span dangerouslySetInnerHTML={{ __html: notice }} />
              </div>
            ))}
          </div>

          <div className="flex items-center justify-between pt-2 border-t border-amber-500/20 flex-wrap gap-2">
            <div className="flex items-center gap-2">
              <Button
                size="sm"
                variant="pill"
                onClick={() => onAcceptDonor(link.our_load_id)}
                className="h-7 text-xs gap-1.5 bg-zinc-100 text-zinc-950 font-semibold"
              >
                <CheckCircle className="w-3.5 h-3.5" />
                Принять новые условия
              </Button>
              <Button
                size="sm"
                variant="pill"
                onClick={() => onSelectOrder(order)}
                className="h-7 text-xs"
              >
                <Edit3 className="w-3 h-3 mr-1" />
                Изменить нашу заявку
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => onDismissDonor(link.our_load_id)}
                className="h-7 text-xs text-[var(--text-tertiary)] hover:text-rose-400"
              >
                Отвязать донора
              </Button>
            </div>

            <div className="text-[11px] text-[var(--text-tertiary)] font-mono">
              Исходный заказчик: {donorFirm} (Код ATI {donorAtiId})
            </div>
          </div>
        </div>
      )}

      {/* 4. БЛОК ЕСЛИ СВЯЗКА НЕ НАСТРОЕНА */}
      {!isCollapsed && !link && (
        <div className="mx-4 mb-3.5 px-3.5 py-2.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-canvas)] flex items-center justify-between text-xs gap-3">
          <div className="flex items-center gap-2 text-[var(--text-secondary)]">
            <AlertTriangle className="w-3.5 h-3.5 text-amber-400/80 shrink-0" />
            <span>
              Экспедиторская связка не настроена: эта заявка ещё не привязана к исходной заявке заказчика на ATI.SU.
            </span>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <Button
              size="sm"
              variant="pill"
              onClick={() => onStealthClone(order)}
              className="h-7 px-3 text-[11px] gap-1"
            >
              <Copy className="w-3 h-3 opacity-70" />
              Найти донора
            </Button>
            <Button
              size="sm"
              variant="ghost"
              onClick={() => onSelectOrder(order)}
              className="h-7 px-2.5 text-[11px]"
            >
              <LinkIcon className="w-3 h-3 mr-1 opacity-70" />
              Привязать вручную
            </Button>
          </div>
        </div>
      )}
    </div>
  );
});
