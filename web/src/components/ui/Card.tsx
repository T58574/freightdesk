import React from 'react';

export interface CardProps extends React.HTMLAttributes<HTMLDivElement> {
  children: React.ReactNode;
  className?: string;
}

export const Card: React.FC<CardProps> = ({ children, className = '', ...props }) => {
  return (
    <div
      className={`bg-[#FAFBFB] dark:bg-[#1C1F24] border border-[#E2E4E8] dark:border-[#2E333D] rounded-lg shadow-xs transition-colors ${className}`}
      {...props}
    >
      {children}
    </div>
  );
};

export const CardHeader: React.FC<React.HTMLAttributes<HTMLDivElement>> = ({
  children,
  className = '',
  ...props
}) => {
  return (
    <div
      className={`px-4 py-3 border-b border-[#E2E4E8] dark:border-[#2E333D] flex items-center justify-between gap-3 ${className}`}
      {...props}
    >
      {children}
    </div>
  );
};

export const CardTitle: React.FC<React.HTMLAttributes<HTMLHeadingElement>> = ({
  children,
  className = '',
  ...props
}) => {
  return (
    <h3
      className={`text-xs font-semibold tracking-wide text-[#181A1F] dark:text-[#EAECEF] uppercase ${className}`}
      {...props}
    >
      {children}
    </h3>
  );
};

export const CardDescription: React.FC<React.HTMLAttributes<HTMLParagraphElement>> = ({
  children,
  className = '',
  ...props
}) => {
  return (
    <p
      className={`text-[11px] text-[#5A606D] dark:text-[#9DA4B0] mt-0.5 ${className}`}
      {...props}
    >
      {children}
    </p>
  );
};

export const CardContent: React.FC<React.HTMLAttributes<HTMLDivElement>> = ({
  children,
  className = '',
  ...props
}) => {
  return (
    <div className={`p-4 ${className}`} {...props}>
      {children}
    </div>
  );
};

export const CardFooter: React.FC<React.HTMLAttributes<HTMLDivElement>> = ({
  children,
  className = '',
  ...props
}) => {
  return (
    <div
      className={`px-4 py-2.5 border-t border-[#E2E4E8] dark:border-[#2E333D] bg-[#F4F5F6]/40 dark:bg-[#16181B]/40 flex items-center justify-between text-xs text-[#5A606D] dark:text-[#9DA4B0] ${className}`}
      {...props}
    >
      {children}
    </div>
  );
};
