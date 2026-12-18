import React from 'react';
import {
  Truck,
  FileText,
  Users,
  UserCheck,
  Settings,
  Sun,
  Moon,
  ChevronLeft,
  ChevronRight,
  Building2,
  Compass,
  EyeOff,
  Flame,
  LogOut,
} from 'lucide-react';
import type { User, RadarStatus } from '../../types';

export type NavTab =
  | 'orders'
  | 'employees'
  | 'owners'
  | 'radar'
  | 'golden_ten'
  | 'stealth'
  | 'documents'
  | 'drivers'
  | 'settings';

export interface SidebarProps {
  activeTab: NavTab;
  setActiveTab: (tab: NavTab) => void;
  user: User | null;
  onLogout: () => void;
  isDark: boolean;
  setIsDark: (dark: boolean) => void;
  isExpanded: boolean;
  setIsExpanded: (expanded: boolean) => void;
  radarStatus?: RadarStatus | null;
}

export const Sidebar: React.FC<SidebarProps> = ({
  activeTab,
  setActiveTab,
  user,
  onLogout,
  isDark,
  setIsDark,
  isExpanded,
  setIsExpanded,
}) => {
  const sections = [
    {
      title: 'Биржа ATI.su',
      items: [
        {
          id: 'orders' as NavTab,
          label: 'Мои грузы и лента',
          icon: Truck,
          liveDot: true,
        },
        {
          id: 'employees' as NavTab,
          label: 'Сотрудники и отдел',
          icon: UserCheck,
        },
        {
          id: 'owners' as NavTab,
          label: 'База заказчиков',
          icon: Building2,
          badge: 'Радар',
        },
        {
          id: 'radar' as NavTab,
          label: 'Разведка контрагентов',
          icon: Compass,
        },
        {
          id: 'golden_ten' as NavTab,
          label: '«Золотая десятка»',
          icon: Flame,
          badge: 'Топ',
        },
        {
          id: 'stealth' as NavTab,
          label: 'Стелс-список',
          icon: EyeOff,
        },
      ],
    },
    {
      title: 'Документы и парк',
      items: [
        {
          id: 'documents' as NavTab,
          label: 'Журнал договоров',
          icon: FileText,
        },
        {
          id: 'drivers' as NavTab,
          label: 'Водители и транспорт',
          icon: Users,
        },
      ],
    },
    {
      title: 'Система',
      items: [
        {
          id: 'settings' as NavTab,
          label: 'Настройки',
          icon: Settings,
        },
      ],
    },
  ];

  return (
    <aside
      className={`h-screen bg-[var(--bg-surface)] border-r border-[var(--border-subtle)] flex flex-col justify-between transition-all duration-200 select-none z-30 shrink-0 ${
        isExpanded ? 'w-56' : 'w-14'
      }`}
    >
      {/* Верх: Логотип + Кнопка раскрытия/сворачивания */}
      <div className="overflow-y-auto flex-1 custom-scrollbar">
        <div className="h-14 border-b border-[var(--border-subtle)] flex items-center justify-between px-3.5 sticky top-0 bg-[var(--bg-surface)] z-10">
          {isExpanded ? (
            <>
              <div className="flex items-center gap-2.5 truncate">
                <div className="w-7 h-7 rounded-lg bg-zinc-800 border border-white/10 flex items-center justify-center text-zinc-100 font-bold text-xs shadow-xs shrink-0">
                  DL
                </div>
                <div className="flex flex-col truncate">
                  <span className="font-semibold text-xs tracking-tight text-[var(--text-primary)] truncate">
                    DocLogista
                  </span>
                  <span className="text-[10px] text-[var(--text-tertiary)] font-mono -mt-0.5">
                    Workspace
                  </span>
                </div>
              </div>
              <button
                onClick={() => setIsExpanded(false)}
                className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] p-1.5 rounded-lg hover:bg-[var(--bg-elevated)] transition-colors cursor-pointer"
                title="Свернуть сайдбар"
              >
                <ChevronLeft className="w-4 h-4" />
              </button>
            </>
          ) : (
            <div className="w-full flex justify-center">
              <button
                onClick={() => setIsExpanded(true)}
                className="text-[var(--text-secondary)] hover:text-[var(--text-primary)] p-1.5 rounded-lg hover:bg-[var(--bg-elevated)] transition-colors cursor-pointer"
                title="Развернуть сайдбар"
              >
                <ChevronRight className="w-4 h-4" />
              </button>
            </div>
          )}
        </div>

        {/* Навигационное меню по разделам */}
        <nav className="p-2 space-y-4 mt-1">
          {sections.map((section, sIdx) => (
            <div key={section.title} className={sIdx > 0 ? 'pt-1' : ''}>
              {isExpanded && (
                <div className="px-2.5 pb-1.5 text-[11px] font-medium text-[var(--text-tertiary)] tracking-tight">
                  {section.title}
                </div>
              )}
              {!isExpanded && sIdx > 0 && (
                <div className="border-t border-[var(--border-subtle)] my-1.5" />
              )}
              <div className="space-y-0.5">
                {section.items.map((item) => {
                  const Icon = item.icon;
                  const isActive = activeTab === item.id;
                  return (
                    <button
                      key={item.id}
                      onClick={() => setActiveTab(item.id)}
                      className={`w-full flex items-center gap-2.5 px-2.5 py-1.5 rounded-lg text-xs font-medium transition-all duration-150 cursor-pointer group relative select-none ${
                        isActive
                          ? 'bg-white/[0.08] text-white font-semibold border border-white/[0.06] shadow-xs'
                          : 'text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[var(--text-primary)]'
                      }`}
                      title={!isExpanded ? item.label : undefined}
                    >
                      <Icon
                        className={`w-4 h-4 shrink-0 transition-colors ${
                          isActive ? 'text-zinc-100' : 'text-[var(--text-tertiary)] group-hover:text-[var(--text-primary)]'
                        }`}
                      />
                      {isExpanded && <span className="truncate">{item.label}</span>}

                      {/* Индикатор LIVE или бейдж */}
                      {isExpanded && item.liveDot && (
                        <span className="ml-auto flex items-center gap-1.5 text-[10px] font-mono px-2 py-0.5 rounded-full bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                          <span className="w-1.5 h-1.5 rounded-full bg-emerald-400 animate-pulse" />
                          LIVE
                        </span>
                      )}

                      {isExpanded && item.badge && !item.liveDot && (
                        <span className="ml-auto text-[10px] font-medium px-2 py-0.5 rounded-full bg-[var(--bg-subtle)] text-[var(--text-secondary)] border border-[var(--border-subtle)]">
                          {item.badge}
                        </span>
                      )}

                      {/* Всплывающая подсказка при свернутом виде */}
                      {!isExpanded && (
                        <span className="absolute left-14 ml-2 px-2.5 py-1 bg-[var(--bg-elevated)] text-[var(--text-primary)] text-xs rounded-lg opacity-0 pointer-events-none group-hover:opacity-100 transition-opacity z-50 whitespace-nowrap shadow-xl border border-[var(--border-strong)]">
                          {item.label}
                        </span>
                      )}
                    </button>
                  );
                })}
              </div>
            </div>
          ))}
        </nav>
      </div>

      {/* Низ: Профиль пользователя + Переключатель темы + Выход */}
      <div className="p-2 border-t border-[var(--border-subtle)] space-y-1">
        {user && isExpanded && (
          <div className="px-2.5 py-1.5 flex items-center justify-between rounded-xl bg-[var(--bg-canvas)] border border-[var(--border-subtle)] mb-1">
            <div className="flex items-center gap-2 min-w-0">
              <div className="w-6 h-6 rounded-full bg-zinc-800 border border-white/10 text-zinc-300 flex items-center justify-center text-[10px] font-semibold shrink-0">
                {(user.full_name || user.email || 'U').charAt(0).toUpperCase()}
              </div>
              <span className="text-xs font-medium text-[var(--text-primary)] truncate">
                {user.full_name || user.email}
              </span>
            </div>
            <button
              onClick={onLogout}
              className="p-1 rounded-lg text-[var(--text-tertiary)] hover:text-rose-400 hover:bg-rose-500/10 transition-colors cursor-pointer"
              title="Выйти из аккаунта"
            >
              <LogOut className="w-3.5 h-3.5" />
            </button>
          </div>
        )}

        <button
          onClick={() => setIsDark(!isDark)}
          className="w-full flex items-center gap-2.5 px-2.5 py-1.5 rounded-xl text-xs text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[var(--text-primary)] transition-colors cursor-pointer"
          title={isDark ? 'Включить светлую тему' : 'Включить темную тему'}
        >
          {isDark ? (
            <Sun className="w-4 h-4 shrink-0 text-amber-400" />
          ) : (
            <Moon className="w-4 h-4 shrink-0" />
          )}
          {isExpanded && <span>{isDark ? 'Светлая тема' : 'Темная тема'}</span>}
        </button>
      </div>
    </aside>
  );
};
