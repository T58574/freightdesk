import React, { useState, useEffect, useRef } from 'react';
import { Gauge, Clock, ShieldCheck, RefreshCw, X } from 'lucide-react';
import type { DailyQuotaStatus } from '../../types';
import { api } from '../../lib/api';

export interface QuotaWidgetProps {
  initialQuota?: DailyQuotaStatus | null;
  onRefresh?: () => Promise<void>;
  className?: string;
}

export const QuotaWidget: React.FC<QuotaWidgetProps> = ({
  initialQuota,
  onRefresh,
  className = '',
}) => {
  const [quota, setQuota] = useState<DailyQuotaStatus | null>(initialQuota || null);
  const [isOpen, setIsOpen] = useState(false);
  const [isRefreshing, setIsRefreshing] = useState(false);
  const [timeUntilReset, setTimeUntilReset] = useState<string>('');
  const popoverRef = useRef<HTMLDivElement>(null);

  // Синхронизация с пропсом initialQuota
  useEffect(() => {
    if (initialQuota) {
      setQuota(initialQuota);
    }
  }, [initialQuota]);

  // Загрузка квоты при открытии или периодически
  const fetchQuota = async () => {
    setIsRefreshing(true);
    try {
      const res = await api.getDailyQuota();
      if (res.success && res.daily_quota) {
        setQuota(res.daily_quota);
      }
    } catch (err) {
      console.warn('Не удалось обновить статус квоты:', err);
    } finally {
      setIsRefreshing(false);
    }
  };

  useEffect(() => {
    if (!quota) {
      void fetchQuota();
    }
  }, []);

  // Таймер обратного отсчета до 00:00 UTC
  useEffect(() => {
    const updateCountdown = () => {
      const now = new Date();
      const nextMidnightUTC = new Date(
        Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate() + 1, 0, 0, 0)
      );
      const diffMs = nextMidnightUTC.getTime() - now.getTime();
      if (diffMs <= 0) {
        setTimeUntilReset('0ч 00м');
        void fetchQuota();
        return;
      }
      const diffHours = Math.floor(diffMs / (1000 * 60 * 60));
      const diffMinutes = Math.floor((diffMs % (1000 * 60 * 60)) / (1000 * 60));
      setTimeUntilReset(`${diffHours}ч ${diffMinutes < 10 ? '0' : ''}${diffMinutes}м`);
    };

    updateCountdown();
    const interval = setInterval(updateCountdown, 30000); // каждые 30 секунд
    return () => clearInterval(interval);
  }, []);

  // Закрытие по клику вне виджета
  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (popoverRef.current && !popoverRef.current.contains(event.target as Node)) {
        setIsOpen(false);
      }
    };
    if (isOpen) {
      document.addEventListener('mousedown', handleClickOutside);
    }
    return () => {
      document.removeEventListener('mousedown', handleClickOutside);
    };
  }, [isOpen]);

  const updatesLimit = quota?.updates_limit || 5000;
  const updatesUsed = quota?.updates_today || 0;
  const updatesPct = Math.min(Math.round((updatesUsed / updatesLimit) * 100), 100);

  const pubLimit = quota?.daily_limit || 500;
  const pubUsed = quota?.published_today || 0;
  const pubPct = Math.min(Math.round((pubUsed / pubLimit) * 100), 100);

  const apiRequestsUsed = quota?.api_requests_today || 0;

  // Цвет индикатора: зелёный -> янтарный -> красный
  const getTrafficColor = (pct: number) => {
    if (pct >= 90) return 'text-[#DC2626] dark:text-[#EF4444] bg-[#FEE2E2] dark:bg-[#450A0A] border-[#FCA5A5] dark:border-[#7F1D1D]';
    if (pct >= 70) return 'text-[#D97706] dark:text-[#F59E0B] bg-[#FEF3C7] dark:bg-[#451A03] border-[#FDE68A] dark:border-[#78350F]';
    return 'text-[#15803D] dark:text-[#22C55E] bg-[#DCFCE7] dark:bg-[#052E16] border-[#86EFAC] dark:border-[#14532D]';
  };

  const getProgressColor = (pct: number) => {
    if (pct >= 90) return 'bg-[#DC2626] dark:bg-[#EF4444]';
    if (pct >= 70) return 'bg-[#D97706] dark:bg-[#F59E0B]';
    return 'bg-[#15803D] dark:bg-[#22C55E]';
  };

  return (
    <div className={`relative ${className}`} ref={popoverRef}>
      {/* Кнопка-бейдж в шапке */}
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className="flex items-center gap-2 px-2.5 py-1 rounded bg-[#F4F5F6] dark:bg-[#16181B] border border-[#CBD0D8] dark:border-[#3F4552] hover:border-[#D97706] dark:hover:border-[#F59E0B] transition-colors cursor-pointer select-none text-[11px]"
        title="Суточные лимиты и счетчик запросов ATI.SU"
      >
        <Gauge className="w-3.5 h-3.5 text-[#D97706] shrink-0" />
        
        <div className="flex items-center gap-1.5 font-mono text-xs">
          <span className="text-[#5A606D] dark:text-[#9DA4B0] text-[10px]">Запросов:</span>
          <span className="font-semibold text-emerald-600 dark:text-emerald-400">
            {apiRequestsUsed}
          </span>
        </div>

        <div className="hidden sm:flex items-center gap-1.5 font-mono text-xs pl-1.5 border-l border-[#CBD0D8] dark:border-[#3F4552]">
          <span className="text-[#5A606D] dark:text-[#9DA4B0] text-[10px]">Ред:</span>
          <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">
            {updatesUsed}
          </span>
          <span className="text-[#88909E] dark:text-[#636B78] text-[10px]">/ 5k</span>
        </div>

        <div className="hidden md:flex items-center gap-1.5 font-mono text-xs pl-1.5 border-l border-[#CBD0D8] dark:border-[#3F4552]">
          <span className="text-[#5A606D] dark:text-[#9DA4B0] text-[10px]">Публ:</span>
          <span className="font-semibold text-[#181A1F] dark:text-[#EAECEF]">
            {pubUsed}
          </span>
          <span className="text-[#88909E] dark:text-[#636B78] text-[10px]">/ {pubLimit}</span>
        </div>

        <span className={`w-2 h-2 rounded-full shrink-0 ${updatesPct >= 90 ? 'bg-[#DC2626] animate-ping' : updatesPct >= 70 ? 'bg-[#D97706]' : 'bg-[#15803D]'}`} />
      </button>

      {/* Выпадающий Popover с подробным аудитом счетчиков */}
      {isOpen && (
        <div className="absolute right-0 top-full mt-2 w-80 sm:w-96 bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] rounded-lg shadow-xl z-50 p-4 text-xs select-none animate-in fade-in zoom-in-95 duration-100">
          <div className="flex items-center justify-between border-b border-[#E2E4E8] dark:border-[#2E333D] pb-2.5 mb-3">
            <div className="flex items-center gap-2">
              <Gauge className="w-4 h-4 text-[#D97706]" />
              <h4 className="font-semibold tracking-wide uppercase text-[#181A1F] dark:text-[#EAECEF]">
                Суточные квоты ATI.SU
              </h4>
            </div>
            <div className="flex items-center gap-1">
              <button
                type="button"
                onClick={async () => {
                  await fetchQuota();
                  if (onRefresh) await onRefresh();
                }}
                disabled={isRefreshing}
                className="p-1 rounded text-[#5A606D] hover:text-[#181A1F] dark:text-[#9DA4B0] dark:hover:text-[#EAECEF] hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer"
                title="Обновить счетчики"
              >
                <RefreshCw className={`w-3.5 h-3.5 ${isRefreshing ? 'animate-spin text-amber-500' : ''}`} />
              </button>
              <button
                type="button"
                onClick={() => setIsOpen(false)}
                className="p-1 rounded text-[#5A606D] hover:text-[#181A1F] dark:text-[#9DA4B0] dark:hover:text-[#EAECEF] hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer"
              >
                <X className="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          {/* Индикатор 0: Фактическое количество запросов к API ATI.SU сегодня */}
          <div className="mb-3.5 p-3 rounded-md bg-emerald-50/50 dark:bg-emerald-950/20 border border-emerald-200 dark:border-emerald-800/40">
            <div className="flex items-center justify-between mb-1">
              <span className="font-medium text-[#181A1F] dark:text-[#EAECEF] flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-emerald-500 animate-pulse" />
                Всего запросов к API ATI.SU сегодня
              </span>
              <span className="text-sm font-mono font-bold text-emerald-600 dark:text-emerald-400 bg-emerald-100 dark:bg-emerald-900/50 px-2 py-0.5 rounded border border-emerald-200 dark:border-emerald-700">
                {apiRequestsUsed}
              </span>
            </div>
            <p className="text-[10px] text-[#5A606D] dark:text-[#9DA4B0] mt-1">
              Сквозной подсчет всех отправленных запросов (поиск грузов, карточки фирм, радар откликов, стелс-клонирование).
            </p>
          </div>

          {/* Индикатор 1: Лимит редактирования (5000 в сутки) */}
          <div className="mb-3.5 p-3 rounded-md bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E2E4E8] dark:border-[#2E333D]">
            <div className="flex items-center justify-between mb-1.5">
              <span className="font-medium text-[#181A1F] dark:text-[#EAECEF]">
                Редактирование грузов (PUT /v2/cargos)
              </span>
              <span className={`text-[10px] font-mono font-bold px-1.5 py-0.2 rounded border ${getTrafficColor(updatesPct)}`}>
                {updatesPct}%
              </span>
            </div>
            <div className="w-full bg-[#CBD0D8] dark:bg-[#3F4552] h-2 rounded-full overflow-hidden mb-1.5">
              <div
                className={`h-full transition-all duration-300 ${getProgressColor(updatesPct)}`}
                style={{ width: `${updatesPct}%` }}
              />
            </div>
            <div className="flex items-center justify-between text-[11px] text-[#5A606D] dark:text-[#9DA4B0] font-mono">
              <span>Использовано: <strong className="text-[#181A1F] dark:text-[#EAECEF]">{updatesUsed}</strong></span>
              <span>Осталось: <strong className="text-[#15803D] dark:text-[#22C55E]">{quota?.updates_remaining ?? (updatesLimit - updatesUsed)}</strong></span>
              <span>Лимит: {updatesLimit}</span>
            </div>
            <p className="text-[10px] text-[#88909E] dark:text-[#636B78] mt-1.5">
              Контролирует автосдвиг дат, правки ставок, контактов и примечаний к заявкам на бирже.
            </p>
          </div>

          {/* Индикатор 2: Лимит публикаций (500*N в сутки) */}
          <div className="mb-3.5 p-3 rounded-md bg-[#F4F5F6] dark:bg-[#16181B] border border-[#E2E4E8] dark:border-[#2E333D]">
            <div className="flex items-center justify-between mb-1.5">
              <span className="font-medium text-[#181A1F] dark:text-[#EAECEF]">
                Публикация грузов (POST /v2/cargos)
              </span>
              <span className={`text-[10px] font-mono font-bold px-1.5 py-0.2 rounded border ${getTrafficColor(pubPct)}`}>
                {pubPct}%
              </span>
            </div>
            <div className="w-full bg-[#CBD0D8] dark:bg-[#3F4552] h-2 rounded-full overflow-hidden mb-1.5">
              <div
                className={`h-full transition-all duration-300 ${getProgressColor(pubPct)}`}
                style={{ width: `${pubPct}%` }}
              />
            </div>
            <div className="flex items-center justify-between text-[11px] text-[#5A606D] dark:text-[#9DA4B0] font-mono">
              <span>Создано: <strong className="text-[#181A1F] dark:text-[#EAECEF]">{pubUsed}</strong></span>
              <span>Осталось: <strong className="text-[#15803D] dark:text-[#22C55E]">{quota?.remaining ?? (pubLimit - pubUsed)}</strong></span>
              <span>Лимит: {pubLimit}</span>
            </div>
            <p className="text-[10px] text-[#88909E] dark:text-[#636B78] mt-1.5">
              Стелс-клонирование грузов доноров (500 постов в сутки на активный контакт ATI.SU).
            </p>
          </div>

          {/* Индикатор 3: Время до сброса лимитов и защита */}
          <div className="p-2.5 rounded bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] space-y-1.5">
            <div className="flex items-center justify-between text-[11px]">
              <span className="flex items-center gap-1.5 text-[#5A606D] dark:text-[#9DA4B0]">
                <Clock className="w-3.5 h-3.5 text-amber-500" />
                Сброс суточных квот (00:00 UTC):
              </span>
              <span className="font-mono font-bold text-[#181A1F] dark:text-[#EAECEF]">
                через {timeUntilReset || '...'}
              </span>
            </div>
            <div className="flex items-center justify-between text-[11px] pt-1 border-t border-[#E2E4E8] dark:border-[#2E333D]">
              <span className="flex items-center gap-1.5 text-[#5A606D] dark:text-[#9DA4B0]">
                <ShieldCheck className="w-3.5 h-3.5 text-emerald-500" />
                Хранилище счетчиков:
              </span>
              <span className="font-medium text-[#15803D] dark:text-[#22C55E]">
                SQLite (Zero Reset)
              </span>
            </div>
          </div>

          <div className="mt-2.5 pt-2 border-t border-[#E2E4E8] dark:border-[#2E333D] text-[10px] text-[#88909E] dark:text-[#636B78] flex items-center justify-between">
            <span>Счетчики привязаны к вашей учётной записи</span>
            <span className="font-mono">152-ФЗ Protected</span>
          </div>
        </div>
      )}
    </div>
  );
};
