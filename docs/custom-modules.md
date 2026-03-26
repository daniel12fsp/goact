# Custom Modules API

The mybar Custom Module API allows you to create your own bar modules using React hooks and the event system.

## Overview

Custom modules can:
- Access system data (CPU, memory, time, etc.)
- Listen to built-in module events
- Access configuration
- Render custom UI components

## Hooks

### useSystemData

Access system data from any event type:

```typescript
import { useSystemData } from '@hooks/useSystemData';

function CustomModule() {
  const systemInfo = useSystemData<SystemInfoData>('system:info');
  const trayItems = useSystemData<TrayItem[]>('tray:update');
  
  return (
    <div>
      CPU: {systemInfo?.cpu_usage}%
    </div>
  );
}
```

Available event types:
- `time:update` - Clock/time updates
- `system:info` - System information (CPU, memory, battery)
- `workspace:update` - i3/Sway workspace changes
- `window:update` - Focused window changes
- `tray:update` - System tray updates
- `monitor:info` - Monitor configuration

### useModuleData

Access data from specific built-in modules:

```typescript
import { useModuleData } from '@hooks/useModuleData';

function CustomModule() {
  const clockData = useModuleData('clock');
  const systemInfo = useModuleData('system');
  const workspaces = useModuleData('workspaces');
  const trayItems = useModuleData('tray');
  
  return (
    <div>
      Time: {clockData?.time}
    </div>
  );
}
```

### useConfig

Access the bar configuration:

```typescript
import { useConfig } from '@hooks/useConfig';

function CustomModule() {
  const config = useConfig();
  
  return (
    <div>
      Bar position: {config.position}
    </div>
  );
}
```

## Creating a Custom Module

### 1. Create Your Module Component

```typescript
// src/modules/CustomModule.tsx
import React from 'react';
import { useSystemData } from '@hooks/useSystemData';
import { useConfig } from '@hooks/useConfig';

interface WeatherData {
  temperature: number;
  description: string;
  icon: string;
}

export const CustomModule: React.FC = () => {
  const config = useConfig();
  const weather = useSystemData<WeatherData>('custom:weather');
  
  if (!weather) {
    return <span className="text-bar-muted">--°C</span>;
  }
  
  return (
    <div className="flex items-center gap-1 px-2">
      <span>{weather.icon}</span>
      <span className="text-bar-fg">{weather.temperature}°C</span>
    </div>
  );
};

export default CustomModule;
```

### 2. Register in Configuration

Add your module to the config:

```json
{
  "modules": [
    {
      "type": "custom",
      "component": "CustomModule",
      "position": "right"
    }
  ]
}
```

### 3. Emit Custom Events (from Rust)

If your module needs data from Rust:

```rust
// In your Rust module
app_handle.emit("custom:weather", json!({
    "data": {
        "temperature": 22,
        "description": "Sunny",
        "icon": "☀️"
    }
}))?;
```

## Example: Weather Module

See `examples/custom-weather-module/` for a complete working example.

## Best Practices

1. **Type Safety**: Always define TypeScript interfaces for your data
2. **Null Handling**: Data may be null initially - handle gracefully
3. **Performance**: Use selectors to prevent unnecessary re-renders
4. **Cleanup**: The hooks handle event unsubscription automatically
5. **Error Boundaries**: Wrap custom modules in ErrorBoundary

## Type Exports

All types are exported from `@/types`:

```typescript
import type { 
  ClockData, 
  SystemInfoData, 
  WorkspaceData,
  TrayItem,
  ConfigState 
} from '@/types';
```
