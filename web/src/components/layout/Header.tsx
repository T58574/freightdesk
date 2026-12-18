import React, { useState, useEffect } from 'react';
import { Plus, Radio, Power, Loader2 } from 'lucide-react';
import { Button } from '../ui/Button';
import { SearchInput } from '../ui/SearchInput';
import { QuotaWidget } from '../ui/QuotaWidget';
import type { RadarStatus } from '../../types';

export interface HeaderProps {
  title: string;
  subtitle?: string;
  searchQuery: string;
  setSearchQuery: (query: string) => void;
  onPollRadar: () => Promise<void>;
  onTogglePolling?: () => Promise<void>;
  onOpenGenerateDoc?: () => void;
  radarStatus?: RadarStatus | null;
  showSearch?: boolean;
}

export const Header: React.FC<HeaderProps> = ({
  title,
  subtitle,
  searchQuery,
  setSearchQuery,
  onPollRadar,
  onTogglePolling,
  onOpenGenerateDoc,
  radarStatus,
  showSearch = false,
}) => {
  const [isScanning, setIsScanning] = useState(false);
  const [isToggling, setIsToggling] = useState(false);
  const [secondsUntilPoll, setSecondsUntilPoll] = useState(180);

  const isPollingEnabled = Boolean(radarStatus?.polling_enabled);

  // 3-минутный таймер обратного отсчета фонового опроса
  useEffect(() => {
    if (!isPollingEnabled) return;

    const timer = setInterval(() => {
      setSecondsUntilPoll((prev) => {
        if (prev <= 1) {
          return 180;
        }
        return prev - 1;
      });
    }, 1000);
    return () => clearInterval(timer);
  }, [isPollingEnabled]);

  const handleManualScan = async () => {
    setIsScanning(true);
    try {
      await onPollRadar();
      setSecondsUntilPoll(180);
    } finally {
      setIsScanning(false);
    }
  };

  const handleToggle = async () => {
    if (!onTogglePolling || isToggling) return;
    setIsToggling(true);
    try {
      await onTogglePolling();
    } finally {
      setIsToggling(false);
    }
  };

  const minutes = Math.floor(secondsUntilPoll / 60);
  const seconds = secondsUntilPoll % 60;
  const timerStr = `${minutes}:${seconds < 10 ? '0' : ''}${seconds}`;

  return (
    <header className="h-14 border-b border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 flex items-center justify-between gap-4 shrink-0 transition-colors select-none">
      {/* Заголовок текущего раздела (Sentence case) */}
      <div className="flex items-center gap-3 min-w-0">
        <div>
          <h1 className="text-sm font-semibold tracking-tight text-[var(--text-primary)] leading-tight">
            {title}
          </h1>
          {subtitle && (
            <p className="text-[11px] text-[var(--text-secondary)] mt-0.5 leading-tight">
              {subtitle}
            </p>
          )}
        </div>
      </div>

      {/* Центральный поиск */}
      {showSearch ? (
        <div className="flex-1 max-w-md">
          <SearchInput
            value={searchQuery}
            onChangeValue={setSearchQuery}
            placeholder="Поиск по городу, грузу, водителю, номеру рейса..."
            sizeVariant="sm"
          />
        </div>
      ) : (
        <div className="flex-1" />
      )}

      {/* Правая секция: Квоты ATI, статус опроса, радар, быстрое действие */}
      <div className="flex items-center gap-2.5 shrink-0">
        {/* Индикатор суточных лимитов ATI.SU */}
        <QuotaWidget
          initialQuota={radarStatus?.daily_quota}
          onRefresh={onPollRadar}
        />

        {/* Статус радара ATI в виде пилюли */}
        {!radarStatus?.configured ? (
          <div
            className="hidden sm:flex items-center gap-2 px-3 py-1 rounded-full bg-amber-500/10 border border-amber-500/20 text-[11px] text-amber-400"
            title="Токен ATI.SU не настроен. Перейдите в настройки для включения радара."
          >
            <span className="w-1.5 h-1.5 rounded-full bg-amber-400" />
            <span className="font-medium">ATI: Не настроен</span>
          </div>
        ) : (
          <div className="flex items-center gap-2">
            {/* Пилюля: Автоопрос ATI */}
            <div
              className={`hidden sm:flex items-center gap-2 px-3 py-1 rounded-full border text-[11px] transition-all ${
                isPollingEnabled
                  ? 'bg-emerald-500/10 border-emerald-500/25 text-emerald-400'
                  : 'bg-[var(--bg-canvas)] border-[var(--border-subtle)] text-[var(--text-secondary)]'
              }`}
              title={
                isPollingEnabled
                  ? `Автоопрос ATI активен (каждые 3 мин). ID: ${radarStatus.ati_id || '—'}. Нажмите переключатель для паузы.`
                  : 'Автоопрос ATI на паузе. Нажмите переключатель для запуска.'
              }
            >
              {/* Светодиодный индикатор */}
              <span
                className={`w-2 h-2 rounded-full shrink-0 transition-all ${
                  isPollingEnabled
                    ? 'bg-emerald-400 animate-pulse ring-2 ring-emerald-500/30'
                    : 'bg-zinc-500'
                }`}
              />

              <span className="text-[var(--text-secondary)] whitespace-nowrap">
                Автоопрос:
              </span>

              <span className="font-mono font-medium text-[11px]">
                {isPollingEnabled ? timerStr : 'пауза'}
              </span>

              {/* Тумблер ВКЛ / ВЫКЛ */}
              {onTogglePolling && (
                <button
                  type="button"
                  onClick={handleToggle}
                  disabled={isToggling}
                  className={`ml-1 px-2 py-0.5 rounded-full text-[10px] font-bold tracking-wider transition-all cursor-pointer flex items-center gap-1 disabled:opacity-50 ${
                    isPollingEnabled
                      ? 'bg-emerald-500 text-black hover:bg-emerald-400'
                      : 'bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-subtle)]'
                  }`}
                  title={isPollingEnabled ? 'Отключить автоопрос' : 'Включить автоопрос'}
                >
                  <Power className="w-2.5 h-2.5" />
                  {isToggling ? '...' : isPollingEnabled ? 'ВКЛ' : 'ВЫКЛ'}
                </button>
              )}
            </div>

            {/* Кнопка ручного сканирования */}
            <button
              type="button"
              onClick={handleManualScan}
              disabled={isScanning}
              className="h-8 px-3 rounded-full border border-[var(--border-subtle)] bg-[var(--bg-canvas)] hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)] transition-all text-xs font-medium flex items-center gap-1.5 cursor-pointer disabled:opacity-50 disabled:cursor-not-allowed"
              title="Выполнить принудительное сканирование биржи ATI.SU"
            >
              {isScanning ? (
                <Loader2 className="w-3.5 h-3.5 animate-spin text-[var(--text-secondary)]" />
              ) : (
                <Radio className="w-3.5 h-3.5 text-[var(--text-secondary)]" />
              )}
              <span>{isScanning ? 'Сканирование...' : 'Сканировать ATI'}</span>
            </button>
          </div>
        )}

        {/* Кнопка «Сформировать договор» (по Референсу 1/2: контрастный чистый CTA) */}
        {onOpenGenerateDoc && (
          <Button
            size="sm"
            variant="primary"
            onClick={onOpenGenerateDoc}
            className="rounded-full text-xs font-medium px-3.5"
          >
            <Plus className="w-3.5 h-3.5 mr-1" />
            Сформировать договор
          </Button>
        )}
      </div>
    </header>
  );
};
