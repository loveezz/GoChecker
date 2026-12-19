import React, { useState } from 'react';
import { AlertTriangle, CheckCircle2, FolderOpen, RefreshCw, UploadCloud, X } from 'lucide-react';
import { formatBytes } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { FolderInspection } from '../types/api';

interface FolderDropzoneProps {
  folder: string;
  inspection: FolderInspection | null;
  loading: boolean;
  onBrowse: () => void;
  onClear: () => void;
  onRefresh: () => void;
  onDropPath: (path: string) => void;
  lang: Lang;
  compact?: boolean;
}

export function FolderDropzone({
  folder,
  inspection,
  loading,
  onBrowse,
  onClear,
  onRefresh,
  onDropPath,
  lang,
  compact = false,
}: FolderDropzoneProps) {
  const [dragActive, setDragActive] = useState(false);

  const handleDragOver = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragActive(true);
  };

  const handleDragLeave = (e: React.DragEvent) => {
    e.preventDefault();
    setDragActive(false);
  };

  const handleDrop = (e: React.DragEvent) => {
    e.preventDefault();
    e.stopPropagation();
    setDragActive(false);
    // Wails native file drop handles OS absolute paths via OnFileDrop event.
    // HTML5 fallback reads path property if exposed by desktop WebView.
    const file = e.dataTransfer.files?.[0] as (File & { path?: string }) | undefined;
    if (file?.path) {
      onDropPath(file.path);
    }
  };

  const formatEntries = inspection ? Object.entries(inspection.formatCounts || {}) : [];

  return (
    <div
      onDragOver={handleDragOver}
      onDragLeave={handleDragLeave}
      onDrop={handleDrop}
      style={{ ['--wails-drop-target' as string]: 'drop' }}
      className={`surface-card rounded-2xl transition-all duration-150 ${
        compact ? 'px-4 py-3' : 'px-5 py-4'
      } ${
        dragActive
          ? 'border-[var(--accent)] ring-2 ring-[var(--accent)]/20'
          : 'hover:border-[var(--border-strong)]'
      }`}
    >
      <div className="flex items-center justify-between gap-4">
        <div className="flex min-w-0 items-center gap-4">
          <div
            className={`flex shrink-0 items-center justify-center rounded-2xl border border-[var(--accent)]/15 bg-[var(--bg-pill-active)] text-[var(--accent)] ${
              compact ? 'h-10 w-10' : 'h-12 w-12'
            }`}
          >
            <UploadCloud size={compact ? 19 : 22} strokeWidth={1.85} />
          </div>

          <div className="min-w-0 flex-1">
            {!folder ? (
              <>
                <div className="text-[14px] font-semibold text-[var(--text-primary)]">
                  {t(lang, 'selectFolderTitle')}
                </div>
                <div className="mt-0.5 text-[12.5px] text-[var(--text-muted)]">
                  {t(lang, 'selectFolderSub')}
                  <span className="ml-2 text-[11.5px] opacity-80">JSON • TXT • Netscape • SQLite</span>
                </div>
              </>
            ) : (
              <>
                <div className="flex flex-wrap items-center gap-2">
                  <span
                    className="selectable truncate font-mono text-[12.5px] font-semibold text-[var(--text-primary)]"
                    title={folder}
                  >
                    {folder}
                  </span>
                  {loading ? (
                    <span className="inline-flex items-center gap-1 rounded-full bg-[var(--bg-surface-muted)] px-2 py-0.5 text-[11px] font-medium text-[var(--text-secondary)]">
                      <RefreshCw size={10} className="animate-spin" />
                      scanning...
                    </span>
                  ) : inspection?.readable && inspection.allowedByPolicy ? (
                    <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/12 px-2 py-0.5 text-[11px] font-semibold text-emerald-700 dark:text-emerald-300">
                      <CheckCircle2 size={11} />
                      {t(lang, 'readable')}
                    </span>
                  ) : (
                    <span className="inline-flex items-center gap-1 rounded-full bg-rose-500/12 px-2 py-0.5 text-[11px] font-semibold text-rose-700 dark:text-rose-300">
                      <AlertTriangle size={11} />
                      {inspection?.allowedByPolicy === false ? t(lang, 'policyBlocked') : t(lang, 'unreadable')}
                    </span>
                  )}
                </div>

                {inspection?.error ? (
                  <div className="mt-1 text-[12px] text-rose-600 dark:text-rose-400">{inspection.error}</div>
                ) : inspection ? (
                  <div className="mt-1 flex flex-wrap items-center gap-2 text-[11.5px] text-[var(--text-secondary)]">
                    <span className="font-medium">
                      {inspection.supportedFiles} {t(lang, 'filesFound')}
                    </span>
                    <span className="text-[var(--text-muted)]">•</span>
                    <span>{formatBytes(inspection.totalBytes)}</span>
                    {formatEntries.map(([fmt, count]) => (
                      <span
                        key={fmt}
                        className="rounded-md border border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] px-1.5 py-0.5 text-[10.5px] font-semibold uppercase tracking-wide text-[var(--text-secondary)]"
                      >
                        {fmt}: {count}
                      </span>
                    ))}
                    {inspection.skippedOversize > 0 && (
                      <span className="text-amber-600 dark:text-amber-400">
                        {inspection.skippedOversize} skipped (size limit)
                      </span>
                    )}
                    {inspection.unreadableFiles > 0 && (
                      <span className="text-rose-600 dark:text-rose-400">
                        {inspection.unreadableFiles} unreadable
                      </span>
                    )}
                  </div>
                ) : null}
              </>
            )}
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          {folder && (
            <>
              <button
                type="button"
                onClick={onRefresh}
                className="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] text-[var(--text-secondary)] transition-colors hover:border-[var(--border-strong)] hover:text-[var(--text-primary)]"
                title="Re-scan folder"
              >
                <RefreshCw size={13} />
              </button>
              <button
                type="button"
                onClick={onClear}
                className="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] text-[var(--text-secondary)] transition-colors hover:border-rose-400/50 hover:text-rose-500"
                title={t(lang, 'clear')}
              >
                <X size={14} />
              </button>
            </>
          )}
          <button
            type="button"
            onClick={onBrowse}
            className="inline-flex items-center gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3.5 py-2 text-[12.5px] font-semibold text-[var(--text-primary)] shadow-[var(--shadow-pill)] transition-all hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
          >
            <FolderOpen size={14} strokeWidth={1.9} />
            <span>{folder ? t(lang, 'change') : t(lang, 'browse')}</span>
          </button>
        </div>
      </div>
    </div>
  );
}
