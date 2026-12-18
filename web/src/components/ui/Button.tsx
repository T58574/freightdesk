import React from 'react';

export interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'outline' | 'ghost' | 'danger' | 'pill' | 'secondary';
  size?: 'sm' | 'md' | 'lg';
  isLoading?: boolean;
}

export const Button: React.FC<ButtonProps> = ({
  children,
  variant = 'primary',
  size = 'md',
  isLoading = false,
  className = '',
  disabled,
  ...props
}) => {
  const isPill = variant === 'pill';
  const baseStyles = `inline-flex items-center justify-center font-medium transition-all duration-150 focus:outline-none focus:ring-2 focus:ring-zinc-400/20 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer select-none ${
    isPill ? 'rounded-full' : 'rounded-xl'
  }`;

  const sizeStyles = {
    sm: isPill ? 'h-7 px-3 text-xs gap-1.5' : 'h-7 px-2.5 text-xs gap-1.5',
    md: isPill ? 'h-8 px-3.5 text-xs gap-2' : 'h-8 px-3 text-[13px] gap-2',
    lg: isPill ? 'h-9 px-4.5 text-sm gap-2' : 'h-9 px-4 text-sm gap-2',
  }[size];

  const variantStyles = {
    primary: 'bg-zinc-900 hover:bg-zinc-800 text-white dark:bg-zinc-100 dark:hover:bg-white dark:text-zinc-950 font-medium shadow-xs border border-transparent',
    secondary: 'bg-zinc-100 hover:bg-zinc-200 text-zinc-900 dark:bg-zinc-800/80 dark:hover:bg-zinc-700 dark:text-zinc-200 border border-[var(--border-subtle)]',
    pill: 'bg-[var(--bg-elevated)] hover:bg-[var(--bg-subtle)] text-[var(--text-primary)] border border-[var(--border-subtle)] hover:border-[var(--border-strong)]',
    outline: 'border border-[var(--border-subtle)] bg-transparent hover:bg-[var(--bg-elevated)] text-[var(--text-primary)]',
    ghost: 'bg-transparent hover:bg-[var(--bg-elevated)] text-[var(--text-secondary)] hover:text-[var(--text-primary)]',
    danger: 'bg-rose-500/15 hover:bg-rose-500/25 text-rose-400 border border-rose-500/30 font-medium',
  }[variant];

  return (
    <button
      className={`${baseStyles} ${sizeStyles} ${variantStyles} ${className}`}
      disabled={disabled || isLoading}
      {...props}
    >
      {isLoading ? (
        <>
          <svg className="animate-spin -ml-1 mr-2 h-3.5 w-3.5 text-current" fill="none" viewBox="0 0 24 24">
            <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
            <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z"></path>
          </svg>
          Загрузка...
        </>
      ) : (
        children
      )}
    </button>
  );
};
