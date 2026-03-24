import React, { useState, useEffect } from 'react';

interface ClockProps {
  format?: string;
  timezone?: string;
  showSeconds?: boolean;
  className?: string;
  onUpdate?: (time: string) => void;
}

const Clock: React.FC<ClockProps> = ({
  format = 'HH:mm',
  timezone = 'local',
  showSeconds = false,
  className = '',
  onUpdate,
}) => {
  const [time, setTime] = useState<string>('');

  useEffect(() => {
    const updateTime = () => {
      const now = new Date();
      let timeString: string;

      try {
        const options: Intl.DateTimeFormatOptions = {
          hour: '2-digit',
          minute: '2-digit',
          ...(showSeconds && { second: '2-digit' }),
          hour12: format.includes('h') || format.includes('A'),
          timeZone: timezone === 'local' ? undefined : timezone,
        };

        timeString = now.toLocaleTimeString('en-US', options);
      } catch (error) {
        console.warn(`Invalid timezone: ${timezone}, falling back to local`);
        timeString = now.toLocaleTimeString('en-US', {
          hour: '2-digit',
          minute: '2-digit',
          ...(showSeconds && { second: '2-digit' }),
          hour12: format.includes('h') || format.includes('A'),
        });
      }

      setTime(timeString);
      onUpdate?.(timeString);
    };

    updateTime();
    const interval = setInterval(updateTime, 1000);

    return () => clearInterval(interval);
  }, [format, timezone, showSeconds, onUpdate]);

  return (
    <span className={`text-bar-fg text-bar font-mono ${className}`}>
      {time}
    </span>
  );
};

export default Clock;
