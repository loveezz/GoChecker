import React, { useMemo, useState } from 'react';
import {
  ArrowLeft,
  FolderOpen,
  History,
  Play,
  RefreshCw,
  Search,
  Trash2,
} from 'lucide-react';
import { ConfirmModal } from '../components/ConfirmModal';
import { PillTab } from '../components/Controls';
import { ProgressPanel } from '../components/ProgressPanel';
import { api } from '../lib/api';
import { formatDateTime, formatDuration } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { Session, SessionDetail, SessionStatus } from '../types/api';

interface SessionsViewProps {
  sessions: Session[];
  onRefresh: () => void;
  onRerun: (session: Session) => void;
  onNotify: (type: 'success' | 'error' | 'info', msg: string) => void;
  lang: Lang;
}

export function SessionsView({
  sessions,
  onRefresh,
  onRerun,
  onNotify,
  lang,
}: SessionsViewProps) {
  const [statusFilter, setStatusFilter] = useState<'all' | SessionStatus>('all');
  const [search, setSearch] = useState('');
  const [selectedDetail, setSelectedDetail] = useState<SessionDetail | null>(null);
  const [confirmClearAll, setConfirmClearAll] = useState(false);
  const [deleteTarget, setDeleteTarget] = useState<Session | null>(null);

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase();
    return sessions.filter((s) => {
      if (statusFilter !== 'all' && s.status !== statusFilter) return false;
      if (q && !`${s.id} ${s.sourceFolder} ${s.selectedCategories.join(' ')}`.toLowerCase().includes(q)) {
        return false;
      }
      return true;
    });
  }, [sessions, statusFilter, search]);

  const openDetail = async (session: Session) => {
    try {
      const detail = await api.getSessionDetail(session.id);
      setSelectedDetail(detail);
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const confirmDelete = async () => {
    if (!deleteTarget) return;
    try {
      await api.deleteSession(deleteTarget.id);
      if (selectedDetail?.session.id === deleteTarget.id) setSelectedDetail(null);
      setDeleteTarget(null);
      onRefresh();
      onNotify('success', 'Session removed from history.');
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const confirmClear = async () => {
    try {
      await api.clearSessions();
      setSelectedDetail(null);
      setConfirmClearAll(false);
      onRefresh();
      onNotify('success', 'Session history cleared.');
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const badgeClass = (status: SessionStatus) => {
    switch (status) {
      case 'Completed':
        return 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300';
      case 'Running':
        return 'bg-[var(--bg-pill-active)] text-[var(--accent)]';
      case 'Cancelled':
        return 'bg-amber-500/12 text-amber-700 dark:text-amber-300';
      default:
        return 'bg-rose-500/12 text-rose-700 dark:text-rose-300';
    }
  };

  if (selectedDetail) {
    return (
      <div className="h-full overflow-y-auto px-6 pt-4 pb-6">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-3">
            <button
              type="button"
              onClick={() => setSelectedDetail(null)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 text-[12.5px] font-medium text-[var(--text-primary)] hover:border-[var(--border-accent)]"
            >
              <ArrowLeft size={14} />
              Back
            </button>
            <div>
              <div className="font-mono text-[12px] font-semibold text-[var(--text-primary)]">
                {selectedDetail.session.id}
              </div>
              <div className="text-[11.5px] text-[var(--text-muted)]">
                {formatDateTime(selectedDetail.session.startedAt)} • {selectedDetail.session.sourceFolder}
              </div>
            </div>
          </div>

          <button
            type="button"
            onClick={() => onRerun(selectedDetail.session)}
            className="inline-flex items-center gap-1.5 rounded-xl bg-[#7c3aed] px-3.5 py-2 text-[12.5px] font-semibold text-white hover:bg-[#6d28d9]"
          >
            <Play size={12.5} fill="currentColor" />
            {t(lang, 'rerun')}
          </button>
        </div>

        <ProgressPanel progress={null} detail={selectedDetail} isChecking={false} lang={lang} />
      </div>
    );
  }

  return (
    <div className="h-full overflow-y-auto px-6 pt-4 pb-6">
      {/* Toolbar */}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          {(['all', 'Completed', 'Running', 'Failed', 'Cancelled'] as const).map((st) => (
            <PillTab
              key={st}
              active={statusFilter === st}
              label={st === 'all' ? 'All' : st}
              badge={
                st === 'all'
                  ? sessions.length
                  : sessions.filter((x) => x.status === st).length
              }
              onClick={() => setStatusFilter(st)}
            />
          ))}
        </div>

        <div className="flex items-center gap-2">
          <div className="relative">
            <Search size={14} className="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-[var(--text-muted)]" />
            <input
              type="text"
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              placeholder="Search sessions..."
              className="w-52 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] py-1.5 pr-3 pl-8.5 text-[12.5px] text-[var(--text-primary)] outline-none focus:border-[var(--border-accent)]"
            />
          </div>
          <button
            type="button"
            onClick={onRefresh}
            className="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] text-[var(--text-secondary)] hover:border-[var(--border-accent)]"
            title="Refresh"
          >
            <RefreshCw size={13.5} />
          </button>
          {sessions.length > 0 && (
            <button
              type="button"
              onClick={() => setConfirmClearAll(true)}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 text-[12px] font-medium text-rose-600 hover:border-rose-400/50 dark:text-rose-400"
            >
              <Trash2 size={13} />
              {t(lang, 'clearHistory')}
            </button>
          )}
        </div>
      </div>

      {/* Table */}
      {filtered.length === 0 ? (
        <div className="surface-card flex flex-col items-center justify-center rounded-2xl py-20 text-center">
          <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-2xl bg-[var(--bg-pill-active)] text-[var(--accent)]">
            <History size={22} />
          </div>
          <p className="text-[13.5px] font-medium text-[var(--text-primary)]">{t(lang, 'noSessions')}</p>
          <p className="mt-1 text-[12px] text-[var(--text-muted)]">{t(lang, 'maskedNote')}</p>
        </div>
      ) : (
        <div className="surface-card overflow-hidden rounded-2xl">
          <div className="overflow-x-auto">
            <table className="w-full border-collapse text-left text-[12.5px]">
              <thead className="border-b border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] text-[11px] font-semibold uppercase tracking-wide text-[var(--text-muted)]">
                <tr>
                  <th className="px-4 py-2.5">ID / Started</th>
                  <th className="px-3 py-2.5">Source folder</th>
                  <th className="px-3 py-2.5">Files</th>
                  <th className="px-3 py-2.5">Records</th>
                  <th className="px-3 py-2.5">Errors</th>
                  <th className="px-3 py-2.5">Duration</th>
                  <th className="px-3 py-2.5">Status</th>
                  <th className="px-4 py-2.5 text-right">Actions</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-subtle)]">
                {filtered.map((s) => (
                  <tr key={s.id} className="transition hover:bg-[var(--bg-hover)]">
                    <td className="px-4 py-3">
                      <div className="font-mono text-[11.5px] font-semibold text-[var(--text-primary)]">
                        {s.id.slice(0, 12)}
                      </div>
                      <div className="text-[11px] text-[var(--text-muted)]">{formatDateTime(s.startedAt)}</div>
                    </td>
                    <td className="max-w-[260px] px-3 py-3">
                      <div className="truncate font-mono text-[11.5px] text-[var(--text-primary)]" title={s.sourceFolder}>
                        {s.sourceFolder}
                      </div>
                      <div className="truncate text-[11px] text-[var(--text-muted)]">
                        {s.selectedCategories.length > 0 ? s.selectedCategories.join(', ') : `${s.selectedServices.length} services`}
                      </div>
                    </td>
                    <td className="px-3 py-3 tabular-nums text-[var(--text-secondary)]">
                      {s.filesProcessed} / {s.filesTotal}
                    </td>
                    <td className="px-3 py-3 font-semibold tabular-nums text-[var(--text-primary)]">
                      {s.recordsFound.toLocaleString()}
                    </td>
                    <td className="px-3 py-3 tabular-nums">
                      <span className={s.errorCount > 0 ? 'font-semibold text-rose-600 dark:text-rose-400' : 'text-[var(--text-muted)]'}>
                        {s.errorCount}
                      </span>
                    </td>
                    <td className="px-3 py-3 tabular-nums text-[var(--text-secondary)]">
                      {formatDuration(s.durationMs)}
                    </td>
                    <td className="px-3 py-3">
                      <span className={`inline-flex rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${badgeClass(s.status)}`}>
                        {s.status}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-right">
                      <div className="inline-flex items-center gap-1">
                        <button
                          type="button"
                          onClick={() => openDetail(s)}
                          className="rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-primary)] hover:border-[var(--border-accent)]"
                        >
                          {t(lang, 'details')}
                        </button>
                        <button
                          type="button"
                          onClick={() => onRerun(s)}
                          className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-[var(--bg-pill-active)] hover:text-[var(--accent)]"
                          title={t(lang, 'rerun')}
                        >
                          <Play size={12.5} />
                        </button>
                        {s.resultsFolder && (
                          <button
                            type="button"
                            onClick={() => api.openFolder(s.resultsFolder)}
                            className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
                            title={t(lang, 'openResults')}
                          >
                            <FolderOpen size={13} />
                          </button>
                        )}
                        <button
                          type="button"
                          onClick={() => setDeleteTarget(s)}
                          className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                          title={t(lang, 'delete')}
                        >
                          <Trash2 size={13} />
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      <ConfirmModal
        open={Boolean(deleteTarget)}
        title="Delete session?"
        body={`Remove session ${deleteTarget?.id.slice(0, 12) || ''} and its aggregated results from history? Source files are not affected.`}
        confirmLabel={t(lang, 'delete')}
        cancelLabel={t(lang, 'cancel')}
        danger
        onConfirm={confirmDelete}
        onCancel={() => setDeleteTarget(null)}
      />

      <ConfirmModal
        open={confirmClearAll}
        title="Clear all session history?"
        body="This permanently removes all recorded session summaries from the local SQLite database. Source files are not affected."
        confirmLabel={t(lang, 'clearHistory')}
        cancelLabel={t(lang, 'cancel')}
        danger
        onConfirm={confirmClear}
        onCancel={() => setConfirmClearAll(false)}
      />
    </div>
  );
}
