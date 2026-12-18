import React from 'react';
import {
  Building2,
  Navigation,
  Package,
  Clock,
  ExternalLink,
  ChevronDown,
  ChevronUp,
  Zap,
  Check,
  Copy,
  AlertTriangle,
  Flame,
} from 'lucide-react';
import type { OwnerRadarEvent } from '../../types';
import { Badge } from '../ui/Badge';
import { Button } from '../ui/Button';

export interface OwnerRadarCardProps {
  event: OwnerRadarEvent;
  isExpanded: boolean;
  copiedId: string | null;
  onToggleExpand: (id: number) => void;
  onCopy: (text: string, id: string) => void;
  onClone?: (event: OwnerRadarEvent) => void;
}

export const OwnerRadarCard: React.FC<OwnerRadarCardProps> = ({
  event,
  isExpanded,
  copiedId,
  onToggleExpand,
  onCopy,
  onClone,
}) => {
  const isClosed = event.event_type === 'closed';
  const isRateChanged = event.event_type === 'rate_changed';

  const timeStr = event.created_at
    ? event.created_at.slice(11, 16) || event.created_at.slice(0, 10)
    : '';

  return (
    <div
      className={`rounded-xl border transition-all ${
        isExpanded
          ? 'bg-[var(--bg-surface)] border-[var(--text-secondary)]/40 shadow-sm'
          : 'bg-[var(--bg-surface)] border-[var(--border-subtle)] hover:border-[var(--text-tertiary)]/50'
      } p-3.5 space-y-2.5`}
    >
      {/* Строка 1: Статус + Фирма + Привязка к клону + Действия */}
      <div className="flex items-center justify-between gap-2 flex-wrap">
        <div className="flex items-center gap-2 flex-wrap min-w-0">
          {/* Статус события */}
          {isClosed ? (
            <Badge variant="danger">Снята</Badge>
          ) : isRateChanged ? (
            <Badge variant="warning">Изменение</Badge>
          ) : (
            <Badge variant="success" withDot>Активная</Badge>
          )}

          {/* Фирма и Код ATI */}
          <span className="font-semibold text-xs text-[var(--text-primary)] truncate flex items-center gap-1.5">
            <Building2 className="w-3.5 h-3.5 text-[var(--text-tertiary)] shrink-0" />
            <span>{event.firm_name}</span>
            <span className="font-mono text-[11px] text-[var(--text-tertiary)] font-normal">
              (ATI: {event.ati_id})
            </span>
          </span>

          {/* Привязка к нашей заявке */}
          {event.is_linked ? (
            <span className="inline-flex items-center gap-1 text-[11px] font-mono px-2 py-0.5 rounded-full bg-amber-500/10 text-amber-600 dark:text-amber-400 border border-amber-500/20 font-medium">
              <AlertTriangle className="w-3 h-3 text-amber-500 shrink-0" />
              Клон № {event.linked_our_number}
            </span>
          ) : (
            <span className="inline-flex items-center text-[10px] px-2 py-0.5 rounded-full bg-[var(--bg-elevated)] text-[var(--text-tertiary)] border border-[var(--border-subtle)]">
              Не привязана
            </span>
          )}

          {/* Время */}
          {timeStr && (
            <span className="text-[11px] text-[var(--text-tertiary)] font-mono flex items-center gap-1">
              <Clock className="w-3 h-3" /> {timeStr}
            </span>
          )}
        </div>

        {/* Правая группа быстрых действий */}
        <div className="flex items-center gap-1.5 ml-auto">
          {/* Номер груза */}
          {event.load_number && event.load_number !== 'б/н' && (
            <button
              onClick={() => onCopy(event.load_number, `num-${event.id}`)}
              className="text-xs font-mono px-2.5 py-1 rounded-full bg-[var(--bg-canvas)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:border-[var(--text-tertiary)] flex items-center gap-1 transition-colors cursor-pointer"
              title="Скопировать номер груза"
            >
              {copiedId === `num-${event.id}` ? (
                <>
                  <Check className="w-3 h-3 text-emerald-500" />
                  <span className="text-emerald-500 font-semibold">Скопировано</span>
                </>
              ) : (
                <>
                  <Copy className="w-3 h-3 opacity-60" />
                  <span>№ {event.load_number}</span>
                </>
              )}
            </button>
          )}

          {/* Ссылка на ATI.SU */}
          {event.load_id && (
            <a
              href={`https://loads.ati.su/#/load/${event.load_id}`}
              target="_blank"
              rel="noreferrer"
              className="text-xs px-2.5 py-1 rounded-full bg-[var(--bg-canvas)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:border-[var(--text-tertiary)] flex items-center gap-1 transition-colors cursor-pointer"
              title="Открыть карточку груза на бирже ATI.SU"
            >
              <ExternalLink className="w-3 h-3 opacity-60" />
              <span>На ATI.SU</span>
            </a>
          )}

          {/* Клонировать */}
          {onClone && !isClosed && (
            <Button
              variant="primary"
              size="sm"
              onClick={() => onClone(event)}
              className="h-7 text-xs px-3 gap-1.5 font-semibold"
              title="Клонировать в диспетчерскую заявку со стелс-маржой"
            >
              <Zap className="w-3.5 h-3.5" />
              <span>Стелс-клон</span>
            </Button>
          )}

          {/* Стрелка раскрытия */}
          <button
            onClick={() => onToggleExpand(event.id)}
            className="w-7 h-7 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-canvas)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] transition-colors flex items-center justify-center cursor-pointer"
            title={isExpanded ? 'Свернуть' : 'Развернуть детали'}
          >
            {isExpanded ? <ChevronUp className="w-3.5 h-3.5" /> : <ChevronDown className="w-3.5 h-3.5" />}
          </button>
        </div>
      </div>

      {/* Строка 2: Маршрут, Груз, Ставка, Тариф */}
      <div className="pt-2 border-t border-[var(--border-subtle)] flex items-center gap-3 text-xs flex-wrap">
        {/* Маршрут */}
        <div className="font-medium text-[var(--text-primary)] flex items-center gap-1.5">
          <Navigation className="w-3.5 h-3.5 text-[var(--text-tertiary)] shrink-0" />
          <span>{event.route || 'Маршрут не указан'}</span>
          {event.distance > 0 && (
            <span className="font-mono text-[var(--text-secondary)] font-normal">
              (~{Math.round(event.distance).toLocaleString('ru-RU')} км)
            </span>
          )}
        </div>

        <span className="text-[var(--border-subtle)]">•</span>

        {/* Груз */}
        <div className="text-[var(--text-secondary)] flex items-center gap-1.5">
          <Package className="w-3.5 h-3.5 text-[var(--text-tertiary)] shrink-0" />
          <span>{event.cargo_info || 'ТНП'}</span>
        </div>

        <span className="text-[var(--border-subtle)]">•</span>

        {/* Ставка */}
        <div className="font-mono font-semibold text-[var(--text-primary)] flex items-center gap-1 bg-[var(--bg-elevated)] px-2.5 py-0.5 rounded-full border border-[var(--border-subtle)]">
          <span>{event.rate_info || 'Договорная'}</span>
        </div>

        {/* Тариф ₽/км */}
        {event.rate_per_km && (
          <>
            <span className="text-[var(--border-subtle)]">•</span>
            <div className="font-mono text-xs text-[var(--text-secondary)] flex items-center gap-1">
              <Flame className="w-3.5 h-3.5 text-zinc-400 shrink-0" />
              <span>{event.rate_per_km}</span>
            </div>
          </>
        )}
      </div>

      {/* Раскрывающийся блок подробностей */}
      {isExpanded && (
        <div className="mt-3 pt-3 border-t border-[var(--border-subtle)] bg-[var(--bg-canvas)] p-3.5 rounded-lg text-xs space-y-2.5 animate-in fade-in duration-150">
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            <div>
              <span className="text-[10px] font-semibold text-[var(--text-tertiary)] block mb-0.5">
                Параметры маршрута
              </span>
              <p className="font-medium text-[var(--text-primary)]">
                {event.route}
              </p>
              <p className="font-mono text-[11px] text-[var(--text-secondary)] mt-0.5">
                Дистанция: {Math.round(event.distance).toLocaleString('ru-RU')} км
              </p>
            </div>

            <div>
              <span className="text-[10px] font-semibold text-[var(--text-tertiary)] block mb-0.5">
                Груз и весогабариты
              </span>
              <p className="font-medium text-[var(--text-primary)]">
                {event.cargo_info}
              </p>
            </div>
          </div>

          {event.message && (
            <div className="pt-2 border-t border-[var(--border-subtle)]">
              <span className="text-[10px] font-semibold text-[var(--text-tertiary)] block mb-0.5">
                Журнал биржи
              </span>
              <p className="text-[11px] text-[var(--text-secondary)]">
                {event.message}
              </p>
            </div>
          )}

          <div className="pt-2 border-t border-[var(--border-subtle)] flex items-center justify-between gap-2">
            <div className="flex items-center gap-2">
              {event.load_number && (
                <button
                  onClick={() => onCopy(event.load_number, `exp-num-${event.id}`)}
                  className="text-xs px-2.5 py-1 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] flex items-center gap-1 font-mono cursor-pointer"
                >
                  <Copy className="w-3 h-3 opacity-60" />
                  Скопировать № {event.load_number}
                </button>
              )}
              {event.load_id && (
                <a
                  href={`https://loads.ati.su/#/load/${event.load_id}`}
                  target="_blank"
                  rel="noreferrer"
                  className="text-xs px-2.5 py-1 rounded-full bg-[var(--bg-surface)] border border-[var(--border-subtle)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] flex items-center gap-1 transition-colors"
                >
                  <ExternalLink className="w-3 h-3 opacity-60" />
                  Открыть на бирже ATI.SU
                </a>
              )}
            </div>

            <button
              onClick={() => onToggleExpand(event.id)}
              className="text-xs text-[var(--text-tertiary)] hover:text-[var(--text-primary)] font-medium flex items-center gap-1 cursor-pointer"
            >
              <ChevronUp className="w-3.5 h-3.5" />
              Свернуть
            </button>
          </div>
        </div>
      )}
    </div>
  );
};
