import React, { useState, useRef, useEffect } from 'react';
import { ChevronDown } from 'lucide-react';

export interface PillSelectOption<T extends string = string> {
  value: T;
  label: string;
  badge?: string;
  icon?: React.ComponentType<{ className?: string }>;
}

export interface PillSelectProps<T extends string = string> {
  value: T;
  onChange: (value: T) => void;
  options: PillSelectOption<T>[];
  placeholder?: string;
  className?: string;
  size?: 'sm' | 'md';
  title?: string;
}

export function PillSelect<T extends string = string>({
  value,
  onChange,
  options,
  placeholder = 'Выбрать...',
  className = '',
  size = 'sm',
  title,
}: PillSelectProps<T>): React.ReactElement {
  const [isOpen, setIsOpen] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);

  const selectedOption = options.find((opt) => opt.value === value);

  useEffect(() => {
    const handleOutsideClick = (e: MouseEvent) => {
      if (containerRef.current && !containerRef.current.contains(e.target as Node)) {
        setIsOpen(false);
      }
    };
    if (isOpen) {
      document.addEventListener('mousedown', handleOutsideClick);
    }
    return () => {
      document.removeEventListener('mousedown', handleOutsideClick);
    };
  }, [isOpen]);

  const sizeClasses =
    size === 'sm' ? 'h-7 px-3 text-xs gap-1.5' : 'h-8 px-3.5 text-xs gap-2';

  return (
    <div className={`relative inline-block ${className}`} ref={containerRef} title={title}>
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className={`ds-pill border border-[var(--border-subtle)] bg-[var(--bg-elevated)] hover:bg-[var(--bg-subtle)] hover:border-[var(--border-strong)] text-[var(--text-primary)] cursor-pointer select-none transition-all duration-150 ${sizeClasses}`}
      >
        <span className="truncate max-w-[140px]">
          {selectedOption ? selectedOption.label : placeholder}
        </span>
        <ChevronDown
          className={`w-3.5 h-3.5 text-[var(--text-secondary)] transition-transform duration-150 shrink-0 ${
            isOpen ? 'rotate-180 text-[var(--accent-primary)]' : ''
          }`}
        />
      </button>

      {isOpen && (
        <div className="absolute right-0 z-50 mt-1 min-w-[160px] max-w-[240px] max-h-60 overflow-y-auto rounded-2xl bg-[var(--bg-surface)] border border-[var(--border-strong)] p-1.5 shadow-xl backdrop-blur-md animate-in fade-in zoom-in-95 duration-100">
          {options.map((opt) => {
            const isSelected = opt.value === value;
            return (
              <button
                key={opt.value}
                type="button"
                onClick={() => {
                  onChange(opt.value);
                  setIsOpen(false);
                }}
                className={`w-full flex items-center justify-between px-3 py-1.5 text-xs rounded-xl text-left cursor-pointer transition-colors ${
                  isSelected
                    ? 'bg-purple-500/15 text-purple-400 font-semibold'
                    : 'text-[var(--text-secondary)] hover:text-[var(--text-primary)] hover:bg-[var(--bg-elevated)]'
                }`}
              >
                <span className="truncate">{opt.label}</span>
                {opt.badge && (
                  <span className="text-[10px] font-mono px-1.5 py-0.5 rounded-full bg-[var(--bg-subtle)] text-[var(--text-tertiary)]">
                    {opt.badge}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      )}
    </div>
  );
}
