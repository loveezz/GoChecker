import React from 'react';
import { Minus, Moon, PanelLeft, Square, Sun, X } from 'lucide-react';
import { api } from '../lib/api';
import { t, type Lang } from '../lib/i18n';

interface TopBarProps {
  sectionLabel: string;
  subLabel: string;
  isOnline: boolean;
  isChecking: boolean;
  isDark: boolean;
  onToggleTheme: () => void;
  onToggleSidebar: () => void;
  lang: Lang;
  dbPath?: string;
}

export function TopBar({
  sectionLabel,
  subLabel,
  isOnline,
  isChecking,
  isDark,
  onToggleTheme,
  onToggleSidebar,
  lang,
  dbPath,
}: TopBarProps) {
  return (
    <header className="wails-drag flex h-[50px] shrink-0 items-center justify-between border-b border-[var(--border-subtle)] px-4">
      <div className="flex min-w-0 items-center gap-3">
        <button
          type="button"
          onClick={onToggleSidebar}
          className="wails-no-drag inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
          title="Toggle sidebar"
        >
          <PanelLeft size={16} strokeWidth={1.85} />
        </button>

        <div className="flex min-w-0 items-center gap-2 text-[13.5px]">
          <span className="text-[var(--text-muted)]">{sectionLabel}</span>
          <span className="text-[var(--text-muted)]/60">/</span>
          <span className="truncate font-semibold text-[var(--text-primary)]">{subLabel}</span>
        </div>
      </div>

      <div className="wails-no-drag flex items-center gap-1.5">
        <div
          className={`mr-1 inline-flex items-center gap-1.5 rounded-full border px-2.5 py-1 text-[10.5px] font-bold tracking-[0.06em] ${
            isOnline
              ? 'border-emerald-500/20 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
              : 'border-amber-500/25 bg-amber-500/10 text-amber-700 dark:text-amber-300'
          }`}
          title={
            isOnline
              ? `Local engine ready • SQLite: ${dbPath || 'initialized'} • Zero outbound cookie transfer`
              : 'Local backend disconnected'
          }
        >
          <span
            className={`h-1.5 w-1.5 rounded-full ${
              isOnline ? (isChecking ? 'bg-violet-500 animate-pulse-soft' : 'bg-emerald-500') : 'bg-amber-500'
            }`}
          />
          {isOnline ? t(lang, 'online') : t(lang, 'offline')}
        </div>

        <button
          type="button"
          onClick={onToggleTheme}
          className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
          title={isDark ? t(lang, 'light') : t(lang, 'dark')}
        >
          {isDark ? <Sun size={15} strokeWidth={1.85} /> : <Moon size={15} strokeWidth={1.85} />}
        </button>

        <div className="ml-1 flex items-center">
          <button
            type="button"
            onClick={() => api.windowMinimize()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
            aria-label="Minimize"
          >
            <Minus size={14} strokeWidth={1.85} />
          </button>
          <button
            type="button"
            onClick={() => api.windowToggleMaximize()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
            aria-label="Maximize"
          >
            <Square size={11.5} strokeWidth={1.85} />
          </button>
          <button
            type="button"
            onClick={() => api.windowClose()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] transition-colors hover:bg-rose-500/90 hover:text-white"
            aria-label="Close"
          >
            <X size={14} strokeWidth={1.85} />
          </button>
        </div>
      </div>
    </header>
  );
}
