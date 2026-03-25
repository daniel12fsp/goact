import React, { useState, useCallback, useEffect, useRef } from 'react';
import { invoke } from '@tauri-apps/api/core';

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

export interface TrayMenuItem {
  id: number;
  label: string;
  enabled: boolean;
  visible: boolean;
  iconName?: string;
  children: TrayMenuItem[];
}

export interface TrayIconProps {
  item: TrayItemData;
  size?: number;
  onClick?: (item: TrayIconProps['item']) => void;
  className?: string;
}

const TrayIcon: React.FC<TrayIconProps> = ({
  item,
  size = 16,
  onClick,
  className = '',
}) => {
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const [menuItems, setMenuItems] = useState<TrayMenuItem[]>([]);
  const [isLoading, setIsLoading] = useState(false);
  const [iconUrl, setIconUrl] = useState<string | null>(null);
  const iconRef = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (item.iconPixmap && item.iconPixmap.length > 0) {
      try {
        const uint8Array = new Uint8Array(item.iconPixmap);
        const blob = new Blob([uint8Array], { type: 'image/png' });
        const url = URL.createObjectURL(blob);
        setIconUrl(url);

        return () => {
          URL.revokeObjectURL(url);
        };
      } catch (error) {
        console.error('Failed to create icon URL:', error);
      }
    }
  }, [item.iconPixmap]);

  const loadMenu = useCallback(async () => {
    if (!item.menuPath) return;

    setIsLoading(true);
    try {
      const menu = await invoke<TrayMenuItem[]>('get_tray_menu', { id: item.id });
      setMenuItems(menu);
    } catch (error) {
      console.error('Failed to load tray menu:', error);
      setMenuItems([]);
    } finally {
      setIsLoading(false);
    }
  }, [item.id, item.menuPath]);

  const handleClick = useCallback(async (event: React.MouseEvent) => {
    event.preventDefault();
    event.stopPropagation();

    const rect = iconRef.current?.getBoundingClientRect();
    const x = rect ? Math.round(rect.x + rect.width / 2) : 0;
    const y = rect ? Math.round(rect.y + rect.height / 2) : 0;

    if (event.button === 0) {
      try {
        await invoke('activate_tray_item', { id: item.id, x, y });
      } catch (error) {
        console.error('Failed to activate tray item:', error);
      }

      if (item.menuPath) {
        await loadMenu();
        setIsMenuOpen(true);
      }
    } else if (event.button === 2) {
      try {
        await invoke('secondary_activate_tray_item', { id: item.id, x, y });
      } catch (error) {
        console.error('Failed to secondary activate tray item:', error);
      }

      if (item.menuPath) {
        await loadMenu();
        setIsMenuOpen(true);
      }
    }

    onClick?.(item);
  }, [item, onClick, loadMenu]);

  const handleMenuItemClick = useCallback(async (menuItem: TrayMenuItem) => {
    if (!menuItem.enabled) return;

    try {
      await invoke('send_tray_menu_event', {
        id: item.id,
        menuId: menuItem.id,
        event: 'clicked',
      });
    } catch (error) {
      console.error('Failed to send tray menu event:', error);
    }

    setIsMenuOpen(false);
  }, [item.id]);

  useEffect(() => {
    const handleClickOutside = (event: MouseEvent) => {
      if (iconRef.current && !iconRef.current.contains(event.target as Node)) {
        setIsMenuOpen(false);
      }
    };

    if (isMenuOpen) {
      document.addEventListener('mousedown', handleClickOutside);
      return () => document.removeEventListener('mousedown', handleClickOutside);
    }
  }, [isMenuOpen]);

  const tooltipText = item.tooltip || item.title || item.id;

  const renderIcon = () => {
    if (iconUrl) {
      return (
        <img
          src={iconUrl}
          alt={tooltipText}
          width={size}
          height={size}
          className="object-contain"
          style={{ width: size, height: size }}
        />
      );
    }

    if (item.iconName) {
      return (
        <svg
          width={size}
          height={size}
          viewBox="0 0 16 16"
          fill="currentColor"
          className="text-bar-fg"
        >
          <rect x="2" y="2" width="12" height="12" rx="2" />
        <text
          x="8"
          y="11"
          textAnchor="middle"
          fill="currentColor"
          fontSize="8"
        >
            {item.iconName.charAt(0).toUpperCase()}
        </text>
        </svg>
      );
    }

    return (
      <svg
        width={size}
        height={size}
        viewBox="0 0 16 16"
        fill="currentColor"
        className="text-bar-fg"
      >
        <circle cx="8" cy="8" r="6" />
      </svg>
    );
  };

  return (
    <div className={`relative inline-block ${className}`}>
      <button
        ref={iconRef}
        onClick={handleClick}
        onContextMenu={handleClick}
        className="p-1 rounded hover:bg-white/10 transition-colors flex items-center justify-center"
        title={tooltipText}
        style={{ width: size + 8, height: size + 8 }}
      >
        {renderIcon()}
      </button>

      {isMenuOpen && (
        <div className="absolute right-0 top-full mt-1 bg-bar-bg border border-bar-border rounded shadow-lg z-50 min-w-[150px] py-1">
          {isLoading ? (
            <div className="px-3 py-2 text-bar-fg/50 text-sm">Loading...</div>
          ) : menuItems.length > 0 ? (
            menuItems.map((menuItem) => (
              <button
                key={menuItem.id}
                onClick={() => handleMenuItemClick(menuItem)}
                disabled={!menuItem.enabled}
                className={`
                  w-full text-left px-3 py-1.5 text-sm
                  ${menuItem.enabled ? 'hover:bg-white/10 text-bar-fg' : 'text-bar-fg/30 cursor-not-allowed'}
                  ${!menuItem.visible ? 'hidden' : ''}
                `}
              >
                {menuItem.label || '...'}
              </button>
            ))
          ) : (
            <div className="px-3 py-2 text-bar-fg/50 text-sm">No menu items</div>
          )}
        </div>
      )}
    </div>
  );
};

export default TrayIcon;
