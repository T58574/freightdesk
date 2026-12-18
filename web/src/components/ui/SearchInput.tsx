import React from 'react';
import { Search, X } from 'lucide-react';

export interface SearchInputProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'onChange'> {
  value: string;
  onChangeValue?: (val: string) => void;
  onChange?: (e: React.ChangeEvent<HTMLInputElement>) => void;
  onClear?: () => void;
  wrapperClassName?: string;
  sizeVariant?: 'sm' | 'md';
}

export const SearchInput: React.FC<SearchInputProps> = ({
  value,
  onChangeValue,
  onChange,
  onClear,
  placeholder = 'Поиск...',
  className = '',
  wrapperClassName = '',
  sizeVariant = 'sm',
  ...props
}) => {
  const heightClass = sizeVariant === 'sm' ? 'h-8 text-xs' : 'h-9 text-[13px]';

  return (
    <div className={`relative flex items-center ${wrapperClassName}`}>
      <Search className="w-3.5 h-3.5 absolute left-2.5 top-1/2 -translate-y-1/2 text-[#88909E] dark:text-[#636B78] pointer-events-none" />
      <input
        type="text"
        value={value}
        onChange={(e) => {
          onChange?.(e);
          onChangeValue?.(e.target.value);
        }}
        placeholder={placeholder}
        className={`w-full ${heightClass} pl-8 pr-8 bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] rounded text-[#181A1F] dark:text-[#EAECEF] placeholder-[#88909E] dark:placeholder-[#636B78] focus:outline-none focus:border-[#D97706] focus:ring-2 focus:ring-amber-500/20 transition-all ${className}`}
        {...props}
      />
      {value && (
        <button
          type="button"
          onClick={() => {
            onChangeValue?.('');
            if (onChange) {
              const syntheticEvent = {
                target: { value: '' },
                currentTarget: { value: '' },
              } as React.ChangeEvent<HTMLInputElement>;
              onChange(syntheticEvent);
            }
            onClear?.();
          }}
          className="absolute right-2 top-1/2 -translate-y-1/2 text-[#88909E] hover:text-[#181A1F] dark:hover:text-[#EAECEF] p-0.5 rounded transition-colors cursor-pointer"
          title="Очистить"
        >
          <X className="w-3.5 h-3.5" />
        </button>
      )}
    </div>
  );
};
