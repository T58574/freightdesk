import React, { useEffect } from 'react';
import { X } from 'lucide-react';

export interface SheetProps {
  isOpen: boolean;
  onClose: () => void;
  title: string;
  subtitle?: string;
  children: React.ReactNode;
}

export const Sheet: React.FC<SheetProps> = ({
  isOpen,
  onClose,
  title,
  subtitle,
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

  return (
    <div className="fixed inset-0 z-50 overflow-hidden">
      {/* Затемняющий фон */}
      <div
        className="fixed inset-0 bg-black/40 backdrop-blur-xs transition-opacity"
        onClick={onClose}
      />

      <div className="fixed inset-y-0 right-0 flex max-w-full pl-10">
        <div className="w-screen max-w-lg bg-[#FAFBFB] dark:bg-[#1C1F24] border-l border-[#E2E4E8] dark:border-[#2E333D] shadow-xl flex flex-col transform transition-transform ease-in-out duration-200">
          {/* Шапка шторки */}
          <div className="px-5 py-4 border-b border-[#E2E4E8] dark:border-[#2E333D] flex items-center justify-between">
            <div>
              <h2 className="text-sm font-semibold text-[#181A1F] dark:text-[#EAECEF] uppercase tracking-wide">
                {title}
              </h2>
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
              <X className="w-5 h-5" />
            </button>
          </div>

          {/* Тело шторки */}
          <div className="flex-1 overflow-y-auto p-5">
            {children}
          </div>
        </div>
      </div>
    </div>
  );
};
