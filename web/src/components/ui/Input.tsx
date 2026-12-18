import React from 'react';

export interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
  isMono?: boolean;
}

export const Input: React.FC<InputProps> = ({
  label,
  error,
  isMono = false,
  className = '',
  id,
  ...props
}) => {
  const inputId = id || (label ? label.toLowerCase().replace(/\s+/g, '-') : undefined);

  return (
    <div className="w-full">
      {label && (
        <label
          htmlFor={inputId}
          className="block text-xs font-medium text-[#5A606D] dark:text-[#9DA4B0] mb-1"
        >
          {label}
        </label>
      )}
      <input
        id={inputId}
        className={`w-full h-8 px-2.5 text-[13px] bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] rounded text-[#181A1F] dark:text-[#EAECEF] placeholder-[#88909E] dark:placeholder-[#636B78] focus:outline-none focus:border-[#D97706] focus:ring-2 focus:ring-amber-500/20 disabled:opacity-50 disabled:bg-[#EAECEF] dark:disabled:bg-[#242830] transition-all ${
          isMono ? 'font-mono tracking-tight' : ''
        } ${error ? 'border-[#DC2626] focus:border-[#DC2626] focus:ring-red-500/20' : ''} ${className}`}
        {...props}
      />
      {error && <p className="mt-1 text-[11px] text-[#DC2626]">{error}</p>}
    </div>
  );
};
