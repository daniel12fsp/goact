import React from 'react';
import Bar from '@components/Bar';
import Section from '@components/Section';
import Clock from '@modules/Clock';
import CpuUsage from '@modules/CpuUsage';
import MemoryUsage from '@modules/MemoryUsage';
import Battery from '@modules/Battery';
import Tray from '@modules/Tray';
import { useAppStore } from '@store/index';
import { useMonitor } from '@hooks/useMonitor';

const App: React.FC = () => {
  const platform = useAppStore((state) => state.ui.platform);
  const { currentMonitor, monitorConfig, isLoading: monitorLoading } = useMonitor();

  if (monitorLoading) {
    return (
      <div className="w-full h-bar bg-bar-bg flex items-center justify-center">
        <span className="text-bar-fg text-bar">Loading...</span>
      </div>
    );
  }

  // Get modules to display based on monitor configuration
  const modules = monitorConfig?.modules || [];

  // Determine what content to show based on modules configuration
  const showWorkspaces = modules.includes('workspaces') || modules.length === 0;
  const showClock = modules.includes('clock') || modules.length === 0;
  const showSystem = modules.includes('system') || modules.length === 0;
  const showBattery = modules.includes('battery') || modules.length === 0;
  const showTray = modules.includes('tray') || modules.length === 0;

  return (
    <Bar position="top" height={28}>
      {/* Left section - Workspaces placeholder */}
      <Section align="left" className="flex items-center gap-2">
        {showWorkspaces ? (
          <span className="text-bar-fg text-bar px-2">Workspaces</span>
        ) : (
          <span className="text-bar-fg text-bar px-2">mybar</span>
        )}
      </Section>

      {/* Center section - Clock */}
      <Section align="center">
        {showClock && <Clock format="HH:mm:ss" showSeconds={true} />}
      </Section>

      {/* Right section - System info and Tray */}
      <Section align="right" className="flex items-center gap-2">
        {showSystem && (
          <>
            <CpuUsage />
            <MemoryUsage />
          </>
        )}
        {showBattery && <Battery />}
        {showTray && <Tray />}
        <span className="text-bar-muted text-bar px-2">
          {currentMonitor?.name || platform}
        </span>
      </Section>
    </Bar>
  );
};

export default App;
