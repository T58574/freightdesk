import React, { useEffect } from 'react';
import { X } from 'lucide-react';

export interface ModalProps {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  maxWidth?: 'sm' | 'md' | 'lg' | 'xl' | '2xl';
  children: React.ReactNode;
}

export const Modal: React.FC<ModalProps> = ({
  isOpen,
  onClose,
  title,
  subtitle,
  maxWidth = 'md',
  children,
}) => {
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && isOpen) {
        onClose();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, onClose]);

  if (!isOpen) return null;

  const maxWidthStyles = {
    sm: 'max-w-sm',
    md: 'max-w-md',
    lg: 'max-w-lg',
    xl: 'max-w-xl',
    '2xl': 'max-w-2xl',
  }[maxWidth];

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto flex items-center justify-center p-4">
      {/* Затемнение */}
      <div
        className="fixed inset-0 bg-black/50 backdrop-blur-xs transition-opacity"
        onClick={onClose}
      />

      <div
        className={`relative w-full ${maxWidthStyles} bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] rounded-lg shadow-2xl overflow-hidden z-10`}
      >
        {/* Шапка */}
        <div className="px-5 py-3.5 border-b border-[#E2E4E8] dark:border-[#2E333D] flex items-center justify-between">
          <div>
            <h3 className="text-sm font-semibold text-[#181A1F] dark:text-[#EAECEF] uppercase tracking-wide">
              {title}
            </h3>
            {subtitle && (
              <p className="text-xs text-[#5A606D] dark:text-[#9DA4B0] mt-0.5">
                {subtitle}
              </p>
            )}
          </div>
          <button
            onClick={onClose}
            className="p-1 rounded text-[#5A606D] hover:text-[#181A1F] dark:text-[#9DA4B0] dark:hover:text-[#EAECEF] hover:bg-[#EAECEF] dark:hover:bg-[#242830] transition-colors cursor-pointer"
          >
            <X className="w-4 h-4" />
          </button>
        </div>

        {/* Контент */}
        <div className="p-5">{children}</div>
      </div>
    </div>
  );
};
