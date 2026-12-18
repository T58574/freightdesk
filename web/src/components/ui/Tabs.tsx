import React from 'react';
import type { LucideIcon } from 'lucide-react';

export interface TabItem {
  id: string;
  label: string;
  count?: number | string;
  icon?: LucideIcon;
  badge?: string;
}

export interface TabsProps {
  tabs: TabItem[];
  activeTab: string;
  onChange: (id: string) => void;
  className?: string;
  variant?: 'pills' | 'underline';
  size?: 'sm' | 'md';
}

export const Tabs: React.FC<TabsProps> = ({
  tabs,
  activeTab,
  onChange,
  className = '',
  variant = 'pills',
  size = 'sm',
}) => {
  const sizeClasses = size === 'sm' ? 'text-xs py-1 px-2.5 gap-1.5' : 'text-sm py-1.5 px-3 gap-2';

  if (variant === 'underline') {
    return (
      <div className={`flex items-center gap-4 border-b border-[#E2E4E8] dark:border-[#2E333D] overflow-x-auto ${className}`}>
        {tabs.map((tab) => {
          const isActive = tab.id === activeTab;
          const Icon = tab.icon;
          return (
            <button
              key={tab.id}
              onClick={() => onChange(tab.id)}
              className={`flex items-center pb-2 border-b-2 font-medium transition-colors whitespace-nowrap cursor-pointer ${
                isActive
                  ? 'border-[#D97706] text-[#D97706] dark:border-[#F59E0B] dark:text-[#F59E0B]'
                  : 'border-transparent text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF]'
              } ${sizeClasses}`}
            >
              {Icon && <Icon className="w-3.5 h-3.5" />}
              <span>{tab.label}</span>
              {tab.count !== undefined && (
                <span
                  className={`ml-1 text-[10px] font-mono px-1.5 py-0.2 rounded-full ${
                    isActive
                      ? 'bg-amber-500/15 text-[#B45309] dark:text-[#FBBF24]'
                      : 'bg-[#EAECEF] dark:bg-[#242830] text-[#5A606D] dark:text-[#9DA4B0]'
                  }`}
                >
                  {tab.count}
                </span>
              )}
            </button>
          );
        })}
      </div>
    );
  }

  return (
    <div className={`flex items-center gap-1 p-1 bg-[#EAECEF] dark:bg-[#242830] rounded-lg overflow-x-auto ${className}`}>
      {tabs.map((tab) => {
        const isActive = tab.id === activeTab;
        const Icon = tab.icon;
        return (
          <button
            key={tab.id}
            onClick={() => onChange(tab.id)}
            className={`flex items-center rounded-md font-medium transition-all whitespace-nowrap cursor-pointer ${sizeClasses} ${
              isActive
                ? 'bg-[#FAFBFB] dark:bg-[#1C1F24] text-[#181A1F] dark:text-[#EAECEF] shadow-xs'
                : 'text-[#5A606D] dark:text-[#9DA4B0] hover:text-[#181A1F] dark:hover:text-[#EAECEF]'
            }`}
          >
            {Icon && <Icon className={`w-3.5 h-3.5 ${isActive ? 'text-[#D97706]' : ''}`} />}
            <span>{tab.label}</span>
            {tab.count !== undefined && (
              <span
                className={`ml-1 text-[10px] font-mono px-1.5 py-0.2 rounded-full ${
                  isActive
                    ? 'bg-amber-500/15 text-[#B45309] dark:text-[#FBBF24] font-semibold'
                    : 'bg-[#CBD0D8]/40 dark:bg-[#3F4552]/40 text-[#5A606D] dark:text-[#9DA4B0]'
                }`}
              >
                {tab.count}
              </span>
            )}
          </button>
        );
      })}
    </div>
  );
};
