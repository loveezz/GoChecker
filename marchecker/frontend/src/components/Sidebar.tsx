import React from 'react';
import {
  ArrowUpDown,
  Copy,
  History,
  KeyRound,
  Settings,
  Zap,
} from 'lucide-react';
import { MarcheckerLogo } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { LicenseState, NavSection } from '../types/api';

interface SidebarProps {
  active: NavSection;
  onSelect: (section: NavSection) => void;
  collapsed: boolean;
  version: string;
  license: LicenseState | null;
  onCopyKey?: () => void;
  lang: Lang;
}

export function Sidebar({
  active,
  onSelect,
  collapsed,
  version,
  license,
  onCopyKey,
  lang,
}: SidebarProps) {
  const navBtn = (section: NavSection, label: string, icon: React.ReactNode) => {
    const isActive = active === section;
    return (
      <button
        type="button"
        onClick={() => onSelect(section)}
        title={collapsed ? label : undefined}
        className={`group relative flex w-full items-center gap-2.5 rounded-xl px-3 py-2 text-[13.5px] font-medium transition-all duration-150 ${
          collapsed ? 'justify-center px-2' : ''
        } ${
          isActive
            ? 'text-[var(--text-primary)] shadow-[inset_0_0_0_1px_rgba(139,92,246,0.16)]'
            : 'text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]'
        }`}
        style={isActive ? { background: 'var(--bg-sidebar-active)' } : undefined}
      >
        <span
          className={`transition-colors ${
            isActive
              ? 'text-[var(--accent)]'
              : 'text-[var(--text-muted)] group-hover:text-[var(--text-secondary)]'
          }`}
        >
          {icon}
        </span>
        {!collapsed && <span className="truncate">{label}</span>}
      </button>
    );
  };

  const licStatusLabel =
    license?.status === 'offline_grace'
      ? 'Offline grace'
      : license?.status === 'active'
        ? 'Active'
        : license?.status || 'Pending';

  const licStatusColor =
    license?.status === 'active'
      ? 'text-emerald-600 dark:text-emerald-400'
      : license?.status === 'offline_grace'
        ? 'text-sky-600 dark:text-sky-400'
        : 'text-amber-600 dark:text-amber-400';

  return (
    <aside
      className={`flex h-full shrink-0 flex-col border-r border-[var(--border-subtle)] transition-[width] duration-200 ${
        collapsed ? 'w-[68px]' : 'w-[218px]'
      }`}
      style={{ backgroundColor: 'var(--bg-sidebar)' }}
    >
      {/* Brand Header */}
      <div className={`flex items-center gap-2.5 px-4 pt-4 pb-5 ${collapsed ? 'justify-center px-2' : ''}`}>
        <MarcheckerLogo size={34} />
        {!collapsed && (
          <div className="min-w-0">
            <div className="truncate text-[13.5px] font-bold tracking-[0.03em] text-[var(--text-primary)]">
              MARCHECKER
            </div>
            <div className="truncate text-[11px] font-medium text-[var(--text-muted)]">
              v{version || '1.0.0'} • @marchecker
            </div>
          </div>
        )}
      </div>

      {/* Navigation Groups */}
      <nav className="flex-1 space-y-5 overflow-y-auto px-3">
        <div>
          {!collapsed && (
            <div className="mb-2 px-3 text-[10.5px] font-semibold tracking-[0.08em] text-[var(--text-muted)]">
              {t(lang, 'tools')}
            </div>
          )}
          <div className="space-y-1">
            {navBtn('checker', t(lang, 'checker'), <Zap size={16} strokeWidth={1.9} />)}
            {navBtn('sorter', t(lang, 'sorter'), <ArrowUpDown size={16} strokeWidth={1.9} />)}
          </div>
        </div>

        <div>
          {!collapsed && (
            <div className="mb-2 px-3 text-[10.5px] font-semibold tracking-[0.08em] text-[var(--text-muted)]">
              {t(lang, 'system')}
            </div>
          )}
          <div className="space-y-1">
            {navBtn('sessions', t(lang, 'sessions'), <History size={16} strokeWidth={1.9} />)}
            {navBtn('settings', t(lang, 'settings'), <Settings size={16} strokeWidth={1.9} />)}
          </div>
        </div>
      </nav>

      {/* Bottom Real License Card (matches reference footer card!) */}
      <div className="p-3">
        <div
          onClick={() => onSelect('settings')}
          className={`cursor-pointer rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2.5 shadow-[var(--shadow-pill)] transition hover:border-[var(--border-accent)] ${
            collapsed ? 'flex items-center justify-center px-2' : ''
          }`}
          title={license?.message}
        >
          {collapsed ? (
            <KeyRound size={15} className="text-[var(--accent)]" />
          ) : (
            <>
              <div className="flex items-center justify-between gap-2">
                <div className="flex min-w-0 items-center gap-1.5 font-mono text-[11px] font-semibold text-[var(--text-primary)]">
                  <KeyRound size={12.5} className="shrink-0 text-[var(--accent)]" />
                  <span className="truncate">{license?.keyPrefix || 'Not activated'}</span>
                </div>
                {license?.keyPrefix && (
                  <button
                    type="button"
                    onClick={(e) => {
                      e.stopPropagation();
                      navigator.clipboard?.writeText(license.keyPrefix || '');
                      onCopyKey?.();
                    }}
                    className="shrink-0 text-[var(--text-muted)] hover:text-[var(--accent)]"
                    title="Copy masked key prefix"
                  >
                    <Copy size={12} />
                  </button>
                )}
              </div>
              <div className="mt-1.5 flex items-center justify-between gap-2 text-[11px]">
                <span className={`font-semibold ${licStatusColor}`}>{licStatusLabel}</span>
                <span className="truncate font-medium text-[var(--text-muted)]">
                  {license?.remainingText || ''}
                </span>
              </div>
            </>
          )}
        </div>
      </div>
    </aside>
  );
}
