import React from 'react';

export interface SegmentItem<T extends string = string> {
  id: T;
  label: React.ReactNode;
  icon?: React.ComponentType<{ className?: string }>;
  count?: number;
  badge?: string;
}

export interface SegmentedControlProps<T extends string = string> {
  items: SegmentItem<T>[];
  value: T;
  onChange: (value: T) => void;
  size?: 'sm' | 'md';
  className?: string;
}

export function SegmentedControl<T extends string = string>({
  items,
  value,
  onChange,
  size = 'md',
  className = '',
}: SegmentedControlProps<T>): React.ReactElement {
  const containerPadding = size === 'sm' ? 'p-0.5' : 'p-1';
  const itemPadding = size === 'sm' ? 'px-2.5 py-1 text-xs' : 'px-3.5 py-1.5 text-xs';

  return (
    <div
      className={`inline-flex items-center rounded-full bg-[var(--bg-canvas)] border border-[var(--border-subtle)] ${containerPadding} ${className}`}
    >
      {items.map((item) => {
        const isActive = item.id === value;
        const Icon = item.icon;

        return (
          <button
            key={item.id}
            type="button"
            onClick={() => onChange(item.id)}
            className={`inline-flex items-center gap-1.5 rounded-full font-medium transition-all duration-150 select-none cursor-pointer ${itemPadding} ${
              isActive
                ? 'bg-[var(--bg-elevated)] text-[var(--text-primary)] shadow-xs border border-[var(--border-subtle)] font-semibold'
                : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]/50'
            }`}
          >
            {Icon && <Icon className="w-3.5 h-3.5 shrink-0 opacity-80" />}
            <span>{item.label}</span>
            {item.count !== undefined && (
              <span
                className={`ml-0.5 text-[11px] font-mono px-1.5 py-0.2 rounded-full ${
                  isActive
                    ? 'bg-[var(--bg-subtle)] text-[var(--text-primary)]'
                    : 'text-[var(--text-tertiary)]'
                }`}
              >
                {item.count}
              </span>
            )}
            {item.badge && (
              <span className="ml-0.5 text-[10px] font-mono font-bold px-1.5 py-0.2 rounded-full bg-purple-500/20 text-purple-300">
                {item.badge}
              </span>
            )}
          </button>
        );
      })}
    </div>
  );
}
