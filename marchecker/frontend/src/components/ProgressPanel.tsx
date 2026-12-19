import React, { useMemo, useState } from 'react';
import {
  AlertTriangle,
  CheckCircle2,
  Clock,
  Copy,
  FileWarning,
  FolderOpen,
  Lock,
  Search,
  ShieldAlert,
  ShieldCheck,
} from 'lucide-react';
import { api } from '../lib/api';
import { formatDuration } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { CheckProgress, MaskedCookieSample, SessionDetail } from '../types/api';

interface ProgressPanelProps {
  progress: CheckProgress | null;
  detail: SessionDetail | null;
  isChecking: boolean;
  lang: Lang;
}

type SampleFilter = 'all' | 'expired' | 'invalid' | 'duplicate' | 'missing_sec';

export function ProgressPanel({ progress, detail, isChecking, lang }: ProgressPanelProps) {
  const [filter, setFilter] = useState<SampleFilter>('all');
  const [search, setSearch] = useState('');
  const [activeServiceId, setActiveServiceId] = useState<string>('all');

  const stats = isChecking && progress
    ? {
        filesProcessed: progress.filesProcessed,
        filesTotal: progress.filesTotal,
        recordsFound: progress.recordsFound,
        validCount: progress.validCount,
        invalidCount: progress.invalidCount,
        expiredCount: progress.expiredCount,
        duplicateCount: progress.duplicateCount,
        errorCount: progress.errorCount,
        durationMs: progress.elapsedMs,
        percent: progress.percent,
        status: progress.status,
      }
    : detail
      ? {
          filesProcessed: detail.session.filesProcessed,
          filesTotal: detail.session.filesTotal,
          recordsFound: detail.session.recordsFound,
          validCount: detail.session.validCount,
          invalidCount: detail.session.invalidCount,
          expiredCount: detail.session.expiredCount,
          duplicateCount: detail.session.duplicateCount,
          errorCount: detail.session.errorCount,
          durationMs: detail.session.durationMs,
          percent: 100,
          status: detail.session.status,
        }
      : null;

  const allSamples = useMemo<MaskedCookieSample[]>(() => {
    if (!detail?.results) return [];
    const out: MaskedCookieSample[] = [];
    for (const r of detail.results) {
      if (activeServiceId !== 'all' && r.serviceId !== activeServiceId) continue;
      out.push(...(r.maskedSamples || []));
    }
    return out;
  }, [detail, activeServiceId]);

  const filteredSamples = useMemo(() => {
    const q = search.trim().toLowerCase();
    return allSamples.filter((s) => {
      if (filter === 'expired' && !s.isExpired) return false;
      if (filter === 'invalid' && s.isValid) return false;
      if (filter === 'duplicate' && !s.isDuplicate) return false;
      if (filter === 'missing_sec' && (s.secure && s.httpOnly)) return false;
      if (q && !`${s.domain} ${s.name} ${s.serviceName || ''} ${s.sourceFile}`.toLowerCase().includes(q)) {
        return false;
      }
      return true;
    });
  }, [allSamples, filter, search]);

  if (!stats) {
    return (
      <div className="surface-card flex flex-col items-center justify-center rounded-2xl px-6 py-16 text-center">
        <div className="mb-3 flex h-12 w-12 items-center justify-center rounded-2xl bg-[var(--bg-pill-active)] text-[var(--accent)]">
          <ShieldCheck size={22} />
        </div>
        <p className="text-[13.5px] font-medium text-[var(--text-primary)]">{t(lang, 'noResultsYet')}</p>
        <p className="mt-1.5 inline-flex items-center gap-1.5 text-[12px] text-[var(--text-muted)]">
          <Lock size={12} />
          {t(lang, 'maskedNote')}
        </p>
      </div>
    );
  }

  const metricCard = (label: string, value: number, accentClass: string, icon: React.ReactNode) => (
    <div className="surface-card rounded-xl px-3.5 py-3">
      <div className="flex items-center justify-between text-[11px] font-medium text-[var(--text-muted)]">
        <span>{label}</span>
        <span className={accentClass}>{icon}</span>
      </div>
      <div className="mt-1 text-[20px] font-bold tabular-nums text-[var(--text-primary)]">
        {value.toLocaleString()}
      </div>
    </div>
  );

  const errors = isChecking ? progress?.recentErrors || [] : detail?.session.errors || [];

  return (
    <div className="space-y-4">
      {/* Progress & Meta Banner */}
      <div className="surface-card rounded-2xl p-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <span
              className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                stats.status === 'Completed'
                  ? 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300'
                  : stats.status === 'Running'
                    ? 'bg-[var(--bg-pill-active)] text-[var(--accent)]'
                    : stats.status === 'Cancelled'
                      ? 'bg-amber-500/12 text-amber-700 dark:text-amber-300'
                      : 'bg-rose-500/12 text-rose-700 dark:text-rose-300'
              }`}
            >
              {stats.status}
            </span>
            <span className="text-[12.5px] font-medium text-[var(--text-secondary)]">
              {stats.filesProcessed} / {stats.filesTotal} files • {formatDuration(stats.durationMs)}
            </span>
            {isChecking && progress?.currentFile && (
              <span className="max-w-[260px] truncate font-mono text-[11.5px] text-[var(--text-muted)]">
                {progress.currentFile}
              </span>
            )}
          </div>

          <div className="flex items-center gap-2">
            <span className="inline-flex items-center gap-1 rounded-lg bg-[var(--bg-surface-muted)] px-2.5 py-1 text-[11px] font-medium text-[var(--text-secondary)]">
              <Lock size={11} className="text-[var(--accent)]" />
              {t(lang, 'maskedNote')}
            </span>
            {detail?.session.resultsFolder && !isChecking && (
              <button
                type="button"
                onClick={() => api.openFolder(detail.session.resultsFolder)}
                className="inline-flex items-center gap-1.5 rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-2.5 py-1 text-[11.5px] font-medium text-[var(--text-primary)] hover:border-[var(--border-accent)]"
              >
                <FolderOpen size={12} />
                {t(lang, 'openResults')}
              </button>
            )}
          </div>
        </div>

        <div className="mt-3 h-2 overflow-hidden rounded-full bg-[var(--bg-surface-muted)]">
          <div
            className="h-full rounded-full bg-gradient-to-r from-violet-500 to-purple-600 transition-all duration-200"
            style={{ width: `${Math.min(100, Math.max(isChecking ? 3 : 0, stats.percent))}%` }}
          />
        </div>
      </div>

      {/* KPI Cards */}
      <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-6">
        {metricCard(t(lang, 'recordsFound'), stats.recordsFound, 'text-[var(--accent)]', <ShieldCheck size={14} />)}
        {metricCard(t(lang, 'validRecords'), stats.validCount, 'text-emerald-500', <CheckCircle2 size={14} />)}
        {metricCard(t(lang, 'invalidRecords'), stats.invalidCount, 'text-rose-500', <FileWarning size={14} />)}
        {metricCard(t(lang, 'expiredRecords'), stats.expiredCount, 'text-amber-500', <Clock size={14} />)}
        {metricCard(t(lang, 'duplicateRecords'), stats.duplicateCount, 'text-sky-500', <Copy size={14} />)}
        {metricCard(t(lang, 'errorsCount'), stats.errorCount, 'text-rose-500', <AlertTriangle size={14} />)}
      </div>

      {/* Per-service breakdown */}
      {detail && detail.results.length > 0 && (
        <div className="surface-card rounded-2xl p-4">
          <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
            <h3 className="text-[13.5px] font-semibold text-[var(--text-primary)]">
              Matched services ({detail.results.length})
            </h3>
            {activeServiceId !== 'all' && (
              <button
                type="button"
                onClick={() => setActiveServiceId('all')}
                className="text-[11.5px] font-medium text-[var(--accent)] hover:underline"
              >
                Show all services
              </button>
            )}
          </div>
          <div className="grid grid-cols-1 gap-2.5 md:grid-cols-2 xl:grid-cols-3">
            {detail.results.map((r) => {
              const selected = activeServiceId === r.serviceId;
              return (
                <button
                  key={r.serviceId}
                  type="button"
                  onClick={() => setActiveServiceId(selected ? 'all' : r.serviceId)}
                  className={`rounded-xl border p-3 text-left transition-all ${
                    selected
                      ? 'border-[var(--border-accent)] bg-[var(--bg-pill-active)]/70'
                      : 'border-[var(--border-subtle)] bg-[var(--bg-surface-solid)]/80 hover:border-[var(--border-strong)]'
                  }`}
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="font-semibold text-[13px] text-[var(--text-primary)]">{r.serviceName}</span>
                    <span className="rounded-md bg-[var(--bg-surface-muted)] px-2 py-0.5 text-[11px] font-semibold tabular-nums text-[var(--text-secondary)]">
                      {r.totalRecords}
                    </span>
                  </div>
                  <div className="mt-1 truncate font-mono text-[11px] text-[var(--text-muted)]">
                    {r.matchedDomains.slice(0, 3).join(', ')}
                  </div>
                  <div className="mt-2 flex flex-wrap gap-1.5 text-[10.5px] font-semibold">
                    <span className="rounded bg-emerald-500/10 px-1.5 py-0.5 text-emerald-700 dark:text-emerald-300">
                      Valid {r.validRecords}
                    </span>
                    {r.expiredRecords > 0 && (
                      <span className="rounded bg-amber-500/10 px-1.5 py-0.5 text-amber-700 dark:text-amber-300">
                        Exp {r.expiredRecords}
                      </span>
                    )}
                    {r.duplicateRecords > 0 && (
                      <span className="rounded bg-sky-500/10 px-1.5 py-0.5 text-sky-700 dark:text-sky-300">
                        Dup {r.duplicateRecords}
                      </span>
                    )}
                    {r.missingSecurityCount > 0 && (
                      <span className="rounded bg-rose-500/10 px-1.5 py-0.5 text-rose-700 dark:text-rose-300">
                        Flags {r.missingSecurityCount}
                      </span>
                    )}
                    <span className="rounded bg-[var(--bg-surface-muted)] px-1.5 py-0.5 text-[var(--text-muted)]">
                      Sec {r.secureCount} / Http {r.httpOnlyCount}
                    </span>
                  </div>
                  {r.warnings.length > 0 && (
                    <div className="mt-2 flex items-center gap-1 text-[11px] text-amber-600 dark:text-amber-400">
                      <ShieldAlert size={12} className="shrink-0" />
                      <span className="truncate">{r.warnings[0]}</span>
                    </div>
                  )}
                </button>
              );
            })}
          </div>
        </div>
      )}

      {/* Masked Cookie Metadata Table */}
      {detail && allSamples.length > 0 && (
        <div className="surface-card overflow-hidden rounded-2xl">
          <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--border-subtle)] px-4 py-3">
            <div className="flex items-center gap-2">
              <div className="relative">
                <Search size={13} className="pointer-events-none absolute top-1/2 left-2.5 -translate-y-1/2 text-[var(--text-muted)]" />
                <input
                  type="text"
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  placeholder="Filter domain or cookie name..."
                  className="w-56 rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] py-1.5 pr-3 pl-8 text-[12px] text-[var(--text-primary)] outline-none focus:border-[var(--border-accent)]"
                />
              </div>
              <div className="flex flex-wrap gap-1">
                {(
                  [
                    ['all', 'All'],
                    ['expired', 'Expired'],
                    ['invalid', 'Invalid'],
                    ['duplicate', 'Duplicates'],
                    ['missing_sec', 'Missing flags'],
                  ] as [SampleFilter, string][]
                ).map(([key, label]) => (
                  <button
                    key={key}
                    type="button"
                    onClick={() => setFilter(key)}
                    className={`rounded-lg px-2.5 py-1 text-[11px] font-medium transition ${
                      filter === key
                        ? 'bg-[var(--bg-pill-active)] text-[var(--accent)]'
                        : 'text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]'
                    }`}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>
            <span className="text-[11.5px] text-[var(--text-muted)]">
              Showing {Math.min(filteredSamples.length, 200)} of {filteredSamples.length} masked entries
            </span>
          </div>

          <div className="max-h-[340px] overflow-auto">
            <table className="w-full border-collapse text-left text-[12px]">
              <thead className="sticky top-0 bg-[var(--bg-surface-muted)] text-[11px] font-semibold uppercase tracking-wide text-[var(--text-muted)]">
                <tr>
                  <th className="px-3.5 py-2">Service / Domain</th>
                  <th className="px-3 py-2">Name</th>
                  <th className="px-3 py-2">Masked Value</th>
                  <th className="px-3 py-2">Attributes</th>
                  <th className="px-3 py-2">Expiry</th>
                  <th className="px-3 py-2">Source</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border-subtle)]">
                {filteredSamples.slice(0, 200).map((s, idx) => (
                  <tr key={`${s.domain}-${s.name}-${idx}`} className="hover:bg-[var(--bg-hover)]">
                    <td className="px-3.5 py-2">
                      <div className="font-medium text-[var(--text-primary)]">{s.serviceName || '—'}</div>
                      <div className="font-mono text-[11px] text-[var(--text-muted)]">{s.domain}</div>
                    </td>
                    <td className="px-3 py-2 font-mono text-[11.5px] text-[var(--text-primary)]">{s.name}</td>
                    <td className="px-3 py-2">
                      <span className="rounded bg-[var(--bg-surface-muted)] px-1.5 py-0.5 font-mono text-[11px] text-[var(--text-secondary)]">
                        {s.maskedValue}
                      </span>
                      <span className="ml-1.5 text-[10.5px] text-[var(--text-muted)]">({s.valueLength})</span>
                    </td>
                    <td className="px-3 py-2">
                      <div className="flex flex-wrap gap-1 text-[10px] font-semibold">
                        <span className={s.secure ? 'rounded bg-emerald-500/10 px-1.5 py-0.5 text-emerald-600 dark:text-emerald-300' : 'rounded bg-[var(--bg-surface-muted)] px-1.5 py-0.5 text-[var(--text-muted)]'}>
                          {s.secure ? 'Secure' : 'NoSec'}
                        </span>
                        <span className={s.httpOnly ? 'rounded bg-emerald-500/10 px-1.5 py-0.5 text-emerald-600 dark:text-emerald-300' : 'rounded bg-[var(--bg-surface-muted)] px-1.5 py-0.5 text-[var(--text-muted)]'}>
                          {s.httpOnly ? 'HttpOnly' : 'NoHttp'}
                        </span>
                        {s.sameSite && (
                          <span className="rounded bg-violet-500/10 px-1.5 py-0.5 text-[var(--accent)]">
                            {s.sameSite}
                          </span>
                        )}
                        {s.isDuplicate && (
                          <span className="rounded bg-sky-500/12 px-1.5 py-0.5 text-sky-600 dark:text-sky-300">
                            Dup
                          </span>
                        )}
                      </div>
                    </td>
                    <td className="px-3 py-2 text-[11px]">
                      {s.isSession ? (
                        <span className="text-[var(--text-muted)]">Session</span>
                      ) : s.isExpired ? (
                        <span className="font-semibold text-amber-600 dark:text-amber-400">Expired</span>
                      ) : (
                        <span className="text-[var(--text-secondary)]">
                          {s.expiresAt ? new Date(s.expiresAt).toLocaleDateString() : '—'}
                        </span>
                      )}
                    </td>
                    <td className="px-3 py-2 font-mono text-[10.5px] text-[var(--text-muted)]">
                      {s.sourceFile} ({s.sourceFormat})
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      )}

      {/* Errors Panel */}
      {errors.length > 0 && (
        <div className="surface-card rounded-2xl border-amber-500/25 p-4">
          <h4 className="mb-2 flex items-center gap-1.5 text-[12.5px] font-semibold text-amber-700 dark:text-amber-300">
            <AlertTriangle size={14} />
            Read & parse errors ({errors.length})
          </h4>
          <div className="max-h-36 space-y-1 overflow-auto font-mono text-[11.5px] text-[var(--text-secondary)]">
            {errors.map((err, i) => (
              <div key={i} className="truncate">
                <span className="font-semibold text-[var(--text-primary)]">{err.file}:</span> {err.message}
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
