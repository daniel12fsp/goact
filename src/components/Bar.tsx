import React from 'react';

interface BarProps {
  monitor?: number | 'all';
  position?: 'top' | 'bottom' | 'left' | 'right';
  height?: number;
  className?: string;
  children: React.ReactNode;
}

const Bar: React.FC<BarProps> = ({
  monitor = 'all',
  position = 'top',
  height = 28,
  className = '',
  children,
}) => {
  const positionClasses = {
    top: 'top-0 left-0 right-0',
    bottom: 'bottom-0 left-0 right-0',
    left: 'top-0 bottom-0 left-0',
    right: 'top-0 bottom-0 right-0',
  };

  return (
    <div
      className={`fixed ${positionClasses[position]} bg-bar-bg flex items-center justify-between px-2 overflow-hidden ${className}`}
      style={{ height: `${height}px` }}
      data-monitor={monitor}
      data-position={position}
    >
      {children}
    </div>
  );
};

export default Bar;
