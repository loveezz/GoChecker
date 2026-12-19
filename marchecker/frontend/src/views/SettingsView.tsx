import React, { useEffect, useState } from 'react';
import {
  Cpu,
  FolderOpen,
  Globe,
  KeyRound,
  LogOut,
  Monitor,
  Moon,
  Palette,
  Plus,
  RefreshCw,
  RotateCcw,
  Save,
  Shield,
  Sun,
  Trash2,
} from 'lucide-react';
import { ConfirmModal } from '../components/ConfirmModal';
import { PillTab, SegmentedControl, Stepper, Toggle } from '../components/Controls';
import { api } from '../lib/api';
import { formatDateTime } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { AppSettings, LicenseState, MaskingLevel, SystemStatus } from '../types/api';

interface SettingsViewProps {
  settings: AppSettings;
  status: SystemStatus | null;
  license: LicenseState | null;
  onLicenseChanged: (next: LicenseState) => void;
  onSave: (next: AppSettings) => Promise<void>;
  onReset: () => Promise<void>;
  onNotify: (type: 'success' | 'error' | 'info', msg: string) => void;
  lang: Lang;
}

type SettingsTab = 'appearance' | 'performance' | 'security' | 'general' | 'license';

export function SettingsView({
  settings,
  status,
  license,
  onLicenseChanged,
  onSave,
  onReset,
  onNotify,
  lang,
}: SettingsViewProps) {
  const [tab, setTab] = useState<SettingsTab>('appearance');
  const [draft, setDraft] = useState<AppSettings>(settings);
  const [dirty, setDirty] = useState(false);
  const [saving, setSaving] = useState(false);
  const [confirmReset, setConfirmReset] = useState(false);
  const [confirmDeactivate, setConfirmDeactivate] = useState(false);
  const [checkingLic, setCheckingLic] = useState(false);

  useEffect(() => {
    setDraft(settings);
    setDirty(false);
  }, [settings]);

  const patchAppearance = (p: Partial<AppSettings['appearance']>) => {
    setDraft((d) => ({ ...d, appearance: { ...d.appearance, ...p } }));
    setDirty(true);
  };
  const patchPerformance = (p: Partial<AppSettings['performance']>) => {
    setDraft((d) => ({ ...d, performance: { ...d.performance, ...p } }));
    setDirty(true);
  };
  const patchSecurity = (p: Partial<AppSettings['security']>) => {
    setDraft((d) => ({ ...d, security: { ...d.security, ...p } }));
    setDirty(true);
  };
  const patchGeneral = (p: Partial<AppSettings['general']>) => {
    setDraft((d) => ({ ...d, general: { ...d.general, ...p } }));
    setDirty(true);
  };

  const handleSave = async () => {
    setSaving(true);
    try {
      await onSave(draft);
      setDirty(false);
    } finally {
      setSaving(false);
    }
  };

  const addAllowedRoot = async () => {
    try {
      const picked = await api.browseFolder('Add allowed source root');
      if (picked && !draft.security.allowedSourceRoots.includes(picked)) {
        patchSecurity({ allowedSourceRoots: [...draft.security.allowedSourceRoots, picked] });
      }
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const pickResultsDir = async () => {
    try {
      const picked = await api.browseFolder('Select default results folder');
      if (picked) patchGeneral({ resultsBaseDir: picked });
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const handleCleanTemp = async () => {
    try {
      const count = await api.cleanupTempFiles();
      onNotify('success', `Removed ${count} temporary items.`);
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const maskPreview =
    draft.security.maskingLevel === 'strict'
      ? '••••••••'
      : draft.security.maskingLevel === 'length_only'
        ? '[redacted, 24 chars]'
        : 'ab••••••9z';

  const row = (label: string, hint: string, control: React.ReactNode) => (
    <div className="flex flex-wrap items-center justify-between gap-4 py-3.5 first:pt-1 last:pb-1">
      <div className="min-w-[200px] flex-1">
        <div className="text-[13px] font-semibold text-[var(--text-primary)]">{label}</div>
        <div className="mt-0.5 text-[12px] text-[var(--text-muted)]">{hint}</div>
      </div>
      <div className="shrink-0">{control}</div>
    </div>
  );

  return (
    <div className="h-full overflow-y-auto px-6 pt-4 pb-6">
      {/* Header sub-tabs + Reset / Save (matches reference Settings layout!) */}
      <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <PillTab
            active={tab === 'appearance'}
            icon={<Palette size={13.5} />}
            label={t(lang, 'appearance')}
            onClick={() => setTab('appearance')}
          />
          <PillTab
            active={tab === 'performance'}
            icon={<Cpu size={13.5} />}
            label={t(lang, 'performance')}
            onClick={() => setTab('performance')}
          />
          <PillTab
            active={tab === 'security'}
            icon={<Shield size={13.5} />}
            label={t(lang, 'security')}
            onClick={() => setTab('security')}
          />
          <PillTab
            active={tab === 'general'}
            icon={<Globe size={13.5} />}
            label={t(lang, 'general')}
            onClick={() => setTab('general')}
          />
          <PillTab
            active={tab === 'license'}
            icon={<KeyRound size={13.5} />}
            label="License"
            onClick={() => setTab('license')}
          />
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setConfirmReset(true)}
            className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3.5 py-2 text-[12.5px] font-medium text-[var(--text-secondary)] shadow-[var(--shadow-pill)] transition hover:border-[var(--border-strong)] hover:text-[var(--text-primary)]"
          >
            <RotateCcw size={13.5} />
            {t(lang, 'resetAll')}
          </button>
          <button
            type="button"
            disabled={!dirty || saving}
            onClick={handleSave}
            className={`inline-flex items-center gap-1.5 rounded-xl px-4 py-2 text-[12.5px] font-semibold text-white transition ${
              dirty
                ? 'bg-[#7c3aed] shadow-[0_3px_12px_rgba(124,58,237,0.28)] hover:bg-[#6d28d9]'
                : 'cursor-not-allowed bg-[var(--accent-btn)] opacity-80'
            }`}
          >
            <Save size={13.5} />
            {saving ? '...' : dirty ? t(lang, 'save') : t(lang, 'saved')}
          </button>
        </div>
      </div>

      {/* Group Content */}
      <div className="surface-card divide-y divide-[var(--border-subtle)] rounded-2xl px-5 py-4">
        {tab === 'appearance' && (
          <>
            {row(
              t(lang, 'themeLabel'),
              'Switch between light, dark, or system color preference.',
              <SegmentedControl
                value={draft.appearance.theme as 'light' | 'dark' | 'system'}
                onChange={(v) => patchAppearance({ theme: v })}
                options={[
                  { value: 'light', label: t(lang, 'light'), icon: <Sun size={13} /> },
                  { value: 'dark', label: t(lang, 'dark'), icon: <Moon size={13} /> },
                  { value: 'system', label: t(lang, 'systemTheme'), icon: <Monitor size={13} /> },
                ]}
              />,
            )}
            {row(
              t(lang, 'opacityLabel'),
              `Adjust surface translucency (${draft.appearance.windowOpacity}%).`,
              <div className="flex items-center gap-3">
                <input
                  type="range"
                  min={75}
                  max={100}
                  value={draft.appearance.windowOpacity}
                  onChange={(e) => patchAppearance({ windowOpacity: Number(e.target.value) })}
                  className="h-1.5 w-36 cursor-pointer accent-[#7c3aed]"
                />
                <span className="w-10 text-right text-[12.5px] font-semibold tabular-nums text-[var(--text-primary)]">
                  {draft.appearance.windowOpacity}%
                </span>
              </div>,
            )}
            {row(
              t(lang, 'reducedMotion'),
              'Minimize transitions and animations across the interface.',
              <Toggle
                checked={draft.appearance.reducedMotion}
                onChange={(v) => patchAppearance({ reducedMotion: v })}
              />,
            )}
            {row(
              t(lang, 'sidebarCollapsed'),
              'Launch Marchecker in compact icon-rail sidebar layout.',
              <Toggle
                checked={draft.appearance.sidebarCollapsed}
                onChange={(v) => patchAppearance({ sidebarCollapsed: v })}
              />,
            )}
          </>
        )}

        {tab === 'performance' && (
          <>
            {row(
              t(lang, 'workerCount'),
              'Bounded goroutine worker pool size for parallel file parsing.',
              <Stepper
                value={draft.performance.workerCount}
                min={1}
                max={32}
                onChange={(v) => patchPerformance({ workerCount: v })}
              />,
            )}
            {row(
              t(lang, 'maxFileSize'),
              'Oversized files are skipped cleanly to guard memory usage.',
              <Stepper
                value={draft.performance.maxFileSizeMB}
                min={1}
                max={500}
                step={5}
                unit="MB"
                onChange={(v) => patchPerformance({ maxFileSizeMB: v })}
              />,
            )}
            {row(
              t(lang, 'maxRecords'),
              'Upper bound of parsed records per single file.',
              <Stepper
                value={draft.performance.maxRecordsPerFile}
                min={1000}
                max={1000000}
                step={25000}
                onChange={(v) => patchPerformance({ maxRecordsPerFile: v })}
              />,
            )}
            {row(
              t(lang, 'bufferSize'),
              'Scanner read buffer size used by Netscape, TXT, and JSON parsers.',
              <Stepper
                value={draft.performance.bufferSizeKB}
                min={16}
                max={1024}
                step={32}
                unit="KB"
                onChange={(v) => patchPerformance({ bufferSizeKB: v })}
              />,
            )}
            {row(
              t(lang, 'memoryLimit'),
              'Soft resource budget guideline for batch operations.',
              <Stepper
                value={draft.performance.memoryLimitMB}
                min={128}
                max={4096}
                step={128}
                unit="MB"
                onChange={(v) => patchPerformance({ memoryLimitMB: v })}
              />,
            )}
            {row(
              t(lang, 'autoSaveResults'),
              'Automatically export a masked JSON summary after each analysis.',
              <Toggle
                checked={draft.performance.autoSaveResults}
                onChange={(v) => patchPerformance({ autoSaveResults: v })}
              />,
            )}
          </>
        )}

        {tab === 'security' && (
          <>
            {row(
              t(lang, 'maskingLevel'),
              `Preview of redacted cookie value: ${maskPreview}`,
              <SegmentedControl<MaskingLevel>
                value={draft.security.maskingLevel}
                onChange={(v) => patchSecurity({ maskingLevel: v })}
                options={[
                  { value: 'strict', label: t(lang, 'strict') },
                  { value: 'standard', label: t(lang, 'standard') },
                  { value: 'length_only', label: t(lang, 'lengthOnly') },
                ]}
              />,
            )}
            {row(
              t(lang, 'historyRetention'),
              `Automatically prune old session summaries (${t(lang, 'keepForever')}).`,
              <Stepper
                value={draft.security.historyRetentionDays}
                min={0}
                max={3650}
                step={15}
                unit="d"
                onChange={(v) => patchSecurity({ historyRetentionDays: v })}
              />,
            )}
            {row(
              t(lang, 'cleanTempOnExit'),
              'Remove temporary read-only SQLite copies when closing the app.',
              <div className="flex items-center gap-3">
                <button
                  type="button"
                  onClick={handleCleanTemp}
                  className="rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 text-[12px] font-medium text-[var(--text-secondary)] hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
                >
                  {t(lang, 'cleanTempNow')}
                </button>
                <Toggle
                  checked={draft.security.cleanTempOnExit}
                  onChange={(v) => patchSecurity({ cleanTempOnExit: v })}
                />
              </div>,
            )}
            <div className="py-3.5">
              <div className="flex flex-wrap items-center justify-between gap-4">
                <div>
                  <div className="text-[13px] font-semibold text-[var(--text-primary)]">
                    {t(lang, 'restrictRoots')}
                  </div>
                  <div className="mt-0.5 text-[12px] text-[var(--text-muted)]">
                    Allow Checker and Sorter to read only from explicitly listed directories.
                  </div>
                </div>
                <Toggle
                  checked={draft.security.restrictToAllowedRoots}
                  onChange={(v) => patchSecurity({ restrictToAllowedRoots: v })}
                />
              </div>

              <div className="mt-3 space-y-2">
                {draft.security.allowedSourceRoots.map((root) => (
                  <div
                    key={root}
                    className="flex items-center justify-between gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] px-3 py-2"
                  >
                    <span className="truncate font-mono text-[12px] text-[var(--text-primary)]">{root}</span>
                    <button
                      type="button"
                      onClick={() =>
                        patchSecurity({
                          allowedSourceRoots: draft.security.allowedSourceRoots.filter((r) => r !== root),
                        })
                      }
                      className="text-[var(--text-muted)] hover:text-rose-500"
                    >
                      <Trash2 size={13.5} />
                    </button>
                  </div>
                ))}
                <button
                  type="button"
                  onClick={addAllowedRoot}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-dashed border-[var(--border-strong)] px-3 py-1.5 text-[12px] font-medium text-[var(--text-secondary)] hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
                >
                  <Plus size={13} />
                  {t(lang, 'addRoot')}
                </button>
              </div>
            </div>
          </>
        )}

        {tab === 'general' && (
          <>
            {row(
              t(lang, 'language'),
              'Select display language for navigation and hints.',
              <SegmentedControl<'en' | 'ru'>
                value={draft.general.language}
                onChange={(v) => patchGeneral({ language: v })}
                options={[
                  { value: 'en', label: 'English' },
                  { value: 'ru', label: 'Русский' },
                ]}
              />,
            )}
            {row(
              t(lang, 'resultsFolder'),
              'Directory where masked JSON analysis reports are stored.',
              <div className="flex items-center gap-2">
                <input
                  type="text"
                  value={draft.general.resultsBaseDir}
                  onChange={(e) => patchGeneral({ resultsBaseDir: e.target.value })}
                  className="w-64 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 font-mono text-[11.5px] text-[var(--text-primary)] outline-none focus:border-[var(--border-accent)]"
                />
                <button
                  type="button"
                  onClick={pickResultsDir}
                  className="inline-flex h-8 w-8 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] text-[var(--text-secondary)] hover:border-[var(--border-accent)]"
                >
                  <FolderOpen size={14} />
                </button>
              </div>,
            )}
            {row(
              t(lang, 'autoUpdates'),
              t(lang, 'autoUpdatesHint'),
              <Toggle
                checked={draft.general.autoCheckUpdates}
                onChange={(v) => patchGeneral({ autoCheckUpdates: v })}
              />,
            )}
            {row(
              t(lang, 'launchAtStartup'),
              'Preference flag for starting Marchecker with your operating system.',
              <Toggle
                checked={draft.general.launchAtStartup}
                onChange={(v) => patchGeneral({ launchAtStartup: v })}
              />,
            )}
            <div className="pt-4">
              <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] p-3.5 text-[12px] text-[var(--text-secondary)]">
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <span className="font-semibold text-[var(--text-primary)]">
                    Marchecker v{draft.general.version}
                  </span>
                  <span className="rounded-md bg-[var(--bg-pill-active)] px-2 py-0.5 text-[11px] font-semibold text-[var(--accent)]">
                    Go + Wails + React + SQLite
                  </span>
                </div>
                <div className="mt-1.5 truncate font-mono text-[11px] text-[var(--text-muted)]">
                  DB: {status?.databasePath || 'initializing...'}
                </div>
                <div className="mt-0.5 text-[11px] text-[var(--text-muted)]">
                  OS: {status?.os || 'desktop'} • Catalog: {status?.serviceCount || 75} services • Local read-only engine
                </div>
              </div>
            </div>
          </>
        )}

        {tab === 'license' && license && (
          <>
            {row(
              'License status & key',
              license.message,
              <div className="flex items-center gap-2">
                <span className="rounded-lg bg-[var(--bg-surface-muted)] px-2.5 py-1 font-mono text-[12px] font-semibold text-[var(--text-primary)]">
                  {license.keyPrefix || 'Not activated'}
                </span>
                <span
                  className={`rounded-full px-2.5 py-0.5 text-[11px] font-bold uppercase ${
                    license.status === 'active'
                      ? 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300'
                      : license.status === 'offline_grace'
                        ? 'bg-sky-500/12 text-sky-700 dark:text-sky-300'
                        : 'bg-amber-500/12 text-amber-700 dark:text-amber-300'
                  }`}
                >
                  {license.status.replace('_', ' ')}
                </span>
              </div>,
            )}
            {row(
              'Plan & validity',
              license.expiresAt ? `Expires ${formatDateTime(license.expiresAt)}` : 'No expiration date (Lifetime)',
              <span className="text-[12.5px] font-semibold capitalize text-[var(--text-primary)]">
                {license.type || '—'} • {license.remainingText || '—'}
              </span>,
            )}
            {row(
              'Activated devices',
              `Installation ID: ${license.deviceId}`,
              <span className="rounded-lg bg-[var(--bg-surface-muted)] px-2.5 py-1 text-[12.5px] font-semibold tabular-nums text-[var(--text-primary)]">
                {license.activeDevices ?? 0} / {license.maxDevices ?? 0}
              </span>,
            )}
            {row(
              'Server verification',
              `Last checked: ${license.lastServerCheckAt ? formatDateTime(license.lastServerCheckAt) : 'Never'} • Grace until: ${license.offlineGraceEndsAt ? formatDateTime(license.offlineGraceEndsAt) : '—'}`,
              <button
                type="button"
                disabled={checkingLic}
                onClick={async () => {
                  setCheckingLic(true);
                  try {
                    const next = await api.validateLicense();
                    onLicenseChanged(next);
                    onNotify(next.allowed ? 'success' : 'error', next.message);
                  } catch (e) {
                    onNotify('error', String(e));
                  } finally {
                    setCheckingLic(false);
                  }
                }}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 text-[12px] font-semibold text-[var(--text-primary)] hover:border-[var(--border-accent)]"
              >
                <RefreshCw size={13} className={checkingLic ? 'animate-spin' : ''} />
                Validate now
              </button>,
            )}
            {row(
              'Transfer to another device',
              'Deactivate this installation on the License Server so your key can be activated elsewhere.',
              <button
                type="button"
                onClick={() => setConfirmDeactivate(true)}
                className="inline-flex items-center gap-1.5 rounded-xl border border-rose-500/30 bg-rose-500/10 px-3 py-1.5 text-[12px] font-semibold text-rose-600 hover:bg-rose-600 hover:text-white dark:text-rose-400"
              >
                <LogOut size={13} />
                Deactivate device
              </button>,
            )}
            <div className="pt-3 text-[11px] text-[var(--text-muted)]">
              <div className="font-mono">
                Integrity: {license.integrityOk ? 'verified' : 'failed'} ({license.integrityNote || 'ok'})
              </div>
              {license.appHash && (
                <div className="mt-0.5 truncate font-mono">SHA-256: {license.appHash}</div>
              )}
            </div>
          </>
        )}
      </div>

      <ConfirmModal
        open={confirmDeactivate}
        title="Deactivate this device?"
        body="This unbinds the current installation from your license key on the server and returns Marchecker to the Activation screen. Your local settings and session history remain intact."
        confirmLabel="Deactivate"
        cancelLabel={t(lang, 'cancel')}
        danger
        onConfirm={async () => {
          setConfirmDeactivate(false);
          try {
            const next = await api.deactivateLicense();
            onLicenseChanged(next);
            onNotify('info', 'Device deactivated.');
          } catch (e) {
            onNotify('error', String(e));
          }
        }}
        onCancel={() => setConfirmDeactivate(false)}
      />

      <ConfirmModal
        open={confirmReset}
        title="Reset all settings?"
        body="Restore Appearance, Performance, Security, and General settings to their privacy-first defaults?"
        confirmLabel={t(lang, 'resetAll')}
        cancelLabel={t(lang, 'cancel')}
        onConfirm={async () => {
          setConfirmReset(false);
          await onReset();
        }}
        onCancel={() => setConfirmReset(false)}
      />
    </div>
  );
}
