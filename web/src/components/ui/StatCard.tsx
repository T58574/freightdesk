import React from 'react';
import type { LucideIcon } from 'lucide-react';

export interface StatCardProps {
  title: string;
  value: string | number;
  subtitle?: string;
  icon?: LucideIcon;
  badge?: string;
  badgeVariant?: 'success' | 'warning' | 'danger' | 'neutral' | 'amber';
  variant?: 'default' | 'amber' | 'emerald' | 'crimson';
  className?: string;
  onClick?: () => void;
}

export const StatCard: React.FC<StatCardProps> = ({
  title,
  value,
  subtitle,
  icon: Icon,
  badge,
  badgeVariant = 'amber',
  variant = 'default',
  className = '',
  onClick,
}) => {
  const borderStyles = {
    default: 'border-[#E2E4E8] dark:border-[#2E333D]',
    amber: 'border-[#FBBF24]/50 dark:border-[#78350F]',
    emerald: 'border-[#86EFAC]/50 dark:border-[#14532D]',
    crimson: 'border-[#FCA5A5]/50 dark:border-[#7F1D1D]',
  }[variant];

  const badgeStyles = {
    success: 'bg-[#DCFCE7] dark:bg-[#052E16] text-[#15803D] dark:text-[#22C55E]',
    warning: 'bg-[#FEF3C7] dark:bg-[#451A03] text-[#D97706] dark:text-[#F59E0B]',
    amber: 'bg-[#FEF3C7] dark:bg-[#3D2605] text-[#B45309] dark:text-[#FBBF24]',
    danger: 'bg-[#FEE2E2] dark:bg-[#450A0A] text-[#DC2626] dark:text-[#EF4444]',
    neutral: 'bg-[#EAECEF] dark:bg-[#242830] text-[#5A606D] dark:text-[#9DA4B0]',
  }[badgeVariant];

  return (
    <div
      onClick={onClick}
      className={`p-3 bg-[#FAFBFB] dark:bg-[#1C1F24] border ${borderStyles} rounded-lg shadow-xs flex flex-col justify-between transition-all ${
        onClick ? 'cursor-pointer hover:border-[#D97706] dark:hover:border-[#F59E0B]' : ''
      } ${className}`}
    >
      <div className="flex items-center justify-between gap-2 mb-1.5">
        <span className="text-[11px] font-medium tracking-wide text-[#5A606D] dark:text-[#9DA4B0] uppercase truncate">
          {title}
        </span>
        {Icon && (
          <div className="p-1 rounded bg-[#EAECEF] dark:bg-[#242830] text-[#5A606D] dark:text-[#9DA4B0]">
            <Icon className="w-3.5 h-3.5" />
          </div>
        )}
      </div>

      <div className="flex items-baseline justify-between gap-2">
        <div className="text-lg font-bold font-mono tracking-tight text-[#181A1F] dark:text-[#EAECEF]">
          {value}
        </div>
        {badge && (
          <span className={`text-[10px] font-mono font-semibold px-1.5 py-0.5 rounded ${badgeStyles}`}>
            {badge}
          </span>
        )}
      </div>

      {subtitle && (
        <p className="text-[10px] text-[#88909E] dark:text-[#636B78] mt-1 truncate">
          {subtitle}
        </p>
      )}
    </div>
  );
};
