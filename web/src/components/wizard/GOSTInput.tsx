import React from 'react';
import { CheckCircle2, AlertTriangle } from 'lucide-react';

export type MaskType = 'passport' | 'dept_code' | 'plate' | 'date' | 'none';

export interface GOSTInputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label: string;
  confidence?: number; // 0.0 - 1.0
  maskType?: MaskType;
  onFieldFocus?: () => void;
  error?: string;
}

export const GOSTInput: React.FC<GOSTInputProps> = ({
  label,
  value,
  onChange,
  confidence,
  maskType = 'none',
  onFieldFocus,
  error,
  className = '',
  ...props
}) => {
  const formatWithMask = (val: string, type: MaskType): string => {
    const raw = val.replace(/[^\wА-Яа-яЁё0-9]/g, '');
    if (type === 'passport') {
      // 45 12 890123
      const nums = raw.replace(/\D/g, '');
      if (nums.length <= 2) return nums;
      if (nums.length <= 4) return `${nums.slice(0, 2)} ${nums.slice(2)}`;
      return `${nums.slice(0, 2)} ${nums.slice(2, 4)} ${nums.slice(4, 10)}`;
    }
    if (type === 'dept_code') {
      // 770-001
      const nums = raw.replace(/\D/g, '');
      if (nums.length <= 3) return nums;
      return `${nums.slice(0, 3)}-${nums.slice(3, 6)}`;
    }
    if (type === 'date') {
      // 12.04.2018
      const nums = raw.replace(/\D/g, '');
      if (nums.length <= 2) return nums;
      if (nums.length <= 4) return `${nums.slice(0, 2)}.${nums.slice(2)}`;
      return `${nums.slice(0, 2)}.${nums.slice(2, 4)}.${nums.slice(4, 8)}`;
    }
    if (type === 'plate') {
      // А 123 ВС 777
      return val.toUpperCase();
    }
    return val;
  };

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    if (maskType !== 'none') {
      const formatted = formatWithMask(e.target.value, maskType);
      e.target.value = formatted;
    }
    if (onChange) {
      onChange(e);
    }
  };

  const isHighConfidence = confidence !== undefined && confidence >= 0.9;
  const isLowConfidence = confidence !== undefined && confidence < 0.9 && confidence > 0;

  return (
    <div className="w-full">
      <div className="flex items-center justify-between mb-1">
        <label className="text-xs font-medium text-[#5A606D] dark:text-[#9DA4B0] flex items-center gap-1.5">
          {label}
        </label>

        {confidence !== undefined && (
          <span
            className={`inline-flex items-center gap-1 text-[10px] font-mono font-semibold px-1.5 py-0.2 rounded border ${
              isHighConfidence
                ? 'bg-[#DCFCE7] dark:bg-[#052E16] text-[#15803D] dark:text-[#22C55E] border-[#86EFAC] dark:border-[#14532D]'
                : isLowConfidence
                ? 'bg-[#FEF3C7] dark:bg-[#451A03] text-[#D97706] dark:text-[#F59E0B] border-[#FDE68A] dark:border-[#78350F]'
                : 'bg-[#EAECEF] dark:bg-[#242830] text-[#5A606D] dark:text-[#9DA4B0] border-[#CBD0D8] dark:border-[#3F4552]'
            }`}
            title={`Уверенность OCR: ${(confidence * 100).toFixed(1)}%`}
          >
            {isHighConfidence && <CheckCircle2 className="w-3 h-3" />}
            {isLowConfidence && <AlertTriangle className="w-3 h-3" />}
            <span>{(confidence * 100).toFixed(0)}%</span>
          </span>
        )}
      </div>

      <input
        value={value}
        onChange={handleChange}
        onFocus={onFieldFocus}
        className={`w-full h-8 px-2.5 text-xs bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#CBD0D8] dark:border-[#3F4552] rounded text-[#181A1F] dark:text-[#EAECEF] placeholder-[#88909E] dark:placeholder-[#636B78] focus:outline-none focus:border-[#D97706] focus:ring-2 focus:ring-amber-500/20 font-mono transition-all ${
          error ? 'border-[#DC2626] focus:border-[#DC2626]' : ''
        } ${isLowConfidence ? 'border-amber-500/60 bg-amber-500/5' : ''} ${className}`}
        {...props}
      />
      {error && <p className="mt-1 text-[10px] text-[#DC2626]">{error}</p>}
    </div>
  );
};
