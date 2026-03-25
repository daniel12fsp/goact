import { useAppStore } from '../index';
import { useCallback } from 'react';

export interface TrayItem {
  id: string;
  service?: string;
  object_path?: string;
  iconName?: string;
  iconPixmap?: number[];
  tooltip?: string;
  status: string;
  menuPath?: string;
  title?: string;
  category?: string;
}

export const useTrayState = () => useAppStore((state) => state.modules.tray);
export const useTrayItems = () => useAppStore((state) => state.modules.tray.items);

export const useTrayActions = () => {
  const updateModule = useAppStore((state) => state.updateModule);

  const setItems = useCallback((items: TrayItem[]) => {
    updateModule('tray', { items });
  }, [updateModule]);

  const addItem = useCallback((item: TrayItem) => {
    const currentItems = useAppStore.getState().modules.tray.items;
    if (!currentItems.find((i) => i.id === item.id)) {
      updateModule('tray', { items: [...currentItems, item] });
    }
  }, [updateModule]);

  const removeItem = useCallback((id: string) => {
    const currentItems = useAppStore.getState().modules.tray.items;
    updateModule('tray', { items: currentItems.filter((i) => i.id !== id) });
  }, [updateModule]);

  const updateItem = useCallback((id: string, updates: Partial<TrayItem>) => {
    const currentItems = useAppStore.getState().modules.tray.items;
    updateModule('tray', {
      items: currentItems.map((i) => (i.id === id ? { ...i, ...updates } : i)),
    });
  }, [updateModule]);

  return {
    setItems,
    addItem,
    removeItem,
    updateItem,
  };
};

export const useTraySelectors = () => {
  const items = useTrayItems();

  return {
    itemCount: items.length,
    activeItems: items.filter((i) => i.status === 'Active'),
    passiveItems: items.filter((i) => i.status === 'Passive'),
    attentionItems: items.filter((i) => i.status === 'NeedsAttention'),
    getItemById: (id: string) => items.find((i) => i.id === id),
    getItemsByCategory: (category: string) =>
      items.filter((i) => i.category === category),
  };
};
