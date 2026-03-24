import React from 'react';
import Bar from '@components/Bar';
import Section from '@components/Section';
import Clock from '@modules/Clock';
import { useAppStore } from '@store/index';

const App: React.FC = () => {
  const platform = useAppStore((state) => state.ui.platform);
  const isLoading = useAppStore((state) => state.ui.isLoading);

  if (isLoading) {
    return (
      <div className="w-full h-bar bg-bar-bg flex items-center justify-center">
        <span className="text-bar-fg text-bar">Loading...</span>
      </div>
    );
  }

  return (
    <Bar position="top" height={28}>
      <Section align="left">
        <span className="text-bar-fg text-bar px-2">mybar</span>
      </Section>
      <Section align="center">
        <Clock format="HH:mm:ss" showSeconds={true} />
      </Section>
      <Section align="right">
        <span className="text-bar-muted text-bar px-2">{platform}</span>
      </Section>
    </Bar>
  );
};

export default App;
