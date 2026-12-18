import React from 'react';
import type { LucideIcon } from 'lucide-react';
import { Button } from './Button';

export interface EmptyStateProps {
  icon?: LucideIcon | React.ReactNode;
  title: string;
  description?: string;
  actionLabel?: string;
  onAction?: () => void;
  className?: string;
}

export const EmptyState: React.FC<EmptyStateProps> = ({
  icon,
  title,
  description,
  actionLabel,
  onAction,
  className = '',
}) => {
  const renderIcon = () => {
    if (!icon) return null;
    if (React.isValidElement(icon)) {
      return <div className="mb-3 flex justify-center">{icon}</div>;
    }
    const IconComponent = icon as LucideIcon;
    return (
      <div className="w-12 h-12 rounded-full bg-[#EAECEF] dark:bg-[#242830] flex items-center justify-center text-[#88909E] dark:text-[#636B78] mb-3">
        <IconComponent className="w-6 h-6 stroke-[1.5]" />
      </div>
    );
  };

  return (
    <div className={`flex flex-col items-center justify-center p-8 text-center select-none ${className}`}>
      {renderIcon()}
      <h4 className="text-xs font-semibold text-[#181A1F] dark:text-[#EAECEF] tracking-wide uppercase">
        {title}
      </h4>
      {description && (
        <p className="text-[11px] text-[#5A606D] dark:text-[#9DA4B0] max-w-sm mt-1 mb-4">
          {description}
        </p>
      )}
      {actionLabel && onAction && (
        <Button size="sm" variant="outline" onClick={onAction}>
          {actionLabel}
        </Button>
      )}
    </div>
  );
};
