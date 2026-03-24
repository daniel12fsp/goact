import React from 'react';

interface SectionProps {
  align: 'left' | 'center' | 'right';
  className?: string;
  children: React.ReactNode;
}

const Section: React.FC<SectionProps> = ({ align, className = '', children }) => {
  const alignClasses = {
    left: 'justify-start',
    center: 'justify-center',
    right: 'justify-end',
  };

  return (
    <div className={`flex-1 flex items-center ${alignClasses[align]} ${className}`}>
      {children}
    </div>
  );
};

export default Section;
