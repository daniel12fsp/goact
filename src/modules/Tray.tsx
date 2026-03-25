import React, { useState, useCallback, useMemo } from 'react';
import ErrorBoundary from '../components/ErrorBoundary';
import { useEvent } from '../contexts/EventContext';
import { useAppStore } from '../store';
import TrayIcon from './TrayIcon';

export interface TrayProps {
  iconSize?: number;
  maxIcons?: number;
  onIconClick?: (item: TrayItemData) => void;
  overflowStrategy?: 'dropdown' | 'scroll' | 'hide';
  className?: string;
}

export interface TrayItemData {
  id: string;
  service: string;
  object_path: string;
  iconName?: string;
  iconPixmap?: number[];
  tooltip?: string;
  status: string;
  menuPath?: string;
  title?: string;
  category?: string;
}

export interface TrayUpdate {
  items: TrayItemData[];
  added?: TrayItemData;
  removed?: string;
  updated?: TrayItemData;
}

interface TrayComponentProps extends TrayProps {}

const TrayComponent: React.FC<TrayComponentProps> = ({
  iconSize = 16,
  maxIcons = 10,
  onIconClick,
  overflowStrategy = 'dropdown',
  className = '',
}) => {
  const [items, setItems] = useState<TrayItemData[]>([]);
  const [isOverflowOpen, setIsOverflowOpen] = useState(false);
  const updateModule = useAppStore((state) => state.updateModule);

  const handleTrayUpdate = useCallback((update: { data?: TrayUpdate }) => {
    if (!update.data) return;

    const { items: newItems, added, removed, updated } = update.data;

    setItems((prevItems) => {
      let nextItems = [...prevItems];

      if (newItems && newItems.length > 0) {
        nextItems = newItems;
      } else {
        if (removed) {
          nextItems = nextItems.filter((item) => item.id !== removed);
        }

        if (updated) {
          nextItems = nextItems.map((item) =>
            item.id === updated.id ? updated : item
          );
        }

        if (added) {
          const exists = nextItems.some((item) => item.id === added.id);
          if (!exists) {
            nextItems.push(added);
          }
        }
      }

      return nextItems;
    });

    updateModule('tray', { items: newItems || items });
  }, [updateModule, items]);

  useEvent<{ data?: TrayUpdate }>('tray:update', handleTrayUpdate);

  const visibleItems = useMemo(() => {
    if (items.length <= maxIcons) {
      return { visible: items, overflow: [] };
    }

    if (overflowStrategy === 'hide') {
      return { visible: items.slice(0, maxIcons), overflow: [] };
    }

    return {
      visible: items.slice(0, maxIcons),
      overflow: items.slice(maxIcons),
    };
  }, [items, maxIcons, overflowStrategy]);

  const handleIconClick = useCallback((item: TrayItemData) => {
    onIconClick?.(item);
  }, [onIconClick]);

  const handleOverflowClick = useCallback(() => {
    setIsOverflowOpen((prev) => !prev);
  }, []);

  const handleOverflowItemClick = useCallback((item: TrayItemData) => {
    handleIconClick(item);
    setIsOverflowOpen(false);
  }, [handleIconClick]);

  if (items.length === 0) {
    return null;
  }

  const containerClasses = [
    'flex',
    'items-center',
    'gap-1',
    overflowStrategy === 'scroll' ? 'overflow-x-auto scrollbar-hide' : '',
    className,
  ].join(' ');

  return (
    <div className={containerClasses}>
      {visibleItems.visible.map((item) => (
        <TrayIcon
          key={item.id}
          item={item}
          size={iconSize}
          onClick={handleIconClick}
        />
      ))}

      {visibleItems.overflow.length > 0 && overflowStrategy === 'dropdown' && (
        <div className="relative">
          <button
            onClick={handleOverflowClick}
            className="p-1 rounded hover:bg-white/10 transition-colors"
            title={`${visibleItems.overflow.length} more icons`}
          >
            <svg
              width={iconSize}
              height={iconSize}
              viewBox="0 0 16 16"
              fill="currentColor"
              className="text-bar-fg"
            >
              <circle cx="3" cy="8" r="1.5" />
              <circle cx="8" cy="8" r="1.5" />
              <circle cx="13" cy="8" r="1.5" />
            </svg>
          </button>

          {isOverflowOpen && (
            <div className="absolute right-0 top-full mt-1 bg-bar-bg border border-bar-border rounded shadow-lg z-50 min-w-[48px] py-1">
              {visibleItems.overflow.map((item) => (
                <TrayIcon
                  key={item.id}
                  item={item}
                  size={iconSize}
                  onClick={handleOverflowItemClick}
                  className="px-2 py-1 hover:bg-white/10"
                />
              ))}
            </div>
          )}
        </div>
      )}
    </div>
  );
};

const Tray: React.FC<TrayProps> = (props) => {
  return (
    <ErrorBoundary
      fallback={null}
      onError={(error) => {
        console.error('Tray module error:', error);
      }}
    >
      <TrayComponent {...props} />
    </ErrorBoundary>
  );
};

export default Tray;
