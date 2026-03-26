import React from 'react';
import { useSystemData } from '../../src/hooks/useSystemData';

// Define your custom data type
interface WeatherData {
  temperature: number;
  description: string;
  icon: string;
  location: string;
}

/**
 * Example Custom Module: Weather Display
 * 
 * This demonstrates how to create a custom module that:
 * - Uses useSystemData to receive custom events
 * - Displays data in the bar
 * - Handles loading and error states
 */
const CustomWeatherModule: React.FC = () => {
  // Subscribe to custom weather events
  const weather = useSystemData<WeatherData>('custom:weather');

  // Loading state
  if (!weather) {
    return (
      <div className="flex items-center gap-1 px-2">
        <span className="text-bar-muted text-sm">--°C</span>
      </div>
    );
  }

  return (
    <div className="flex items-center gap-2 px-2" title={weather.description}>
      {/* Weather icon */}
      <span className="text-lg" role="img" aria-label={weather.description}>
        {weather.icon}
      </span>
      
      {/* Temperature */}
      <span className="text-bar-fg text-sm font-medium">
        {weather.temperature}°C
      </span>
      
      {/* Location (hidden on small screens) */}
      <span className="text-bar-muted text-xs hidden sm:inline">
        {weather.location}
      </span>
    </div>
  );
};

export default CustomWeatherModule;
