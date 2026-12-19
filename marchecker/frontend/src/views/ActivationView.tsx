import React, { useState } from 'react';
import {
  AlertTriangle,
  Ban,
  CheckCircle2,
  Clock,
  ExternalLink,
  KeyRound,
  Loader2,
  Minus,
  Moon,
  RefreshCw,
  ShieldAlert,
  ShieldCheck,
  Square,
  Sun,
  X,
} from 'lucide-react';
import { api } from '../lib/api';
import { MarcheckerLogo } from '../lib/brandIcons';
import type { LicenseState, LicenseStatus } from '../types/api';

interface ActivationViewProps {
  license: LicenseState;
  isDark: boolean;
  onToggleTheme: () => void;
  onActivated: (next: LicenseState) => void;
}

function formatLicenseKeyInput(raw: string): string {
  let clean = raw.toUpperCase().replace(/[^A-Z0-9]/g, '');
  if (clean.startsWith('MC')) {
    clean = clean.slice(2);
  }
  clean = clean.slice(0, 16);
  const groups: string[] = [];
  for (let i = 0; i < clean.length; i += 4) {
    groups.push(clean.slice(i, i + 4));
  }
  return groups.length > 0 ? `MC-${groups.join('-')}` : '';
}

function statusMeta(st: LicenseStatus): { label: string; cls: string; icon: React.ReactNode } {
  switch (st) {
    case 'active':
      return {
        label: 'Active',
        cls: 'border-emerald-500/25 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
        icon: <CheckCircle2 size={15} />,
      };
    case 'offline_grace':
      return {
        label: 'Offline grace',
        cls: 'border-sky-500/25 bg-sky-500/10 text-sky-700 dark:text-sky-300',
        icon: <Clock size={15} />,
      };
    case 'expired':
      return {
        label: 'Expired',
        cls: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300',
        icon: <Clock size={15} />,
      };
    case 'revoked':
      return {
        label: 'Revoked',
        cls: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
        icon: <Ban size={15} />,
      };
    case 'blocked':
      return {
        label: 'Blocked',
        cls: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
        icon: <ShieldAlert size={15} />,
      };
    case 'invalid':
      return {
        label: 'Invalid',
        cls: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
        icon: <AlertTriangle size={15} />,
      };
    default:
      return {
        label: 'Pending activation',
        cls: 'border-[var(--border-accent)] bg-[var(--bg-pill-active)] text-[var(--accent)]',
        icon: <KeyRound size={15} />,
      };
  }
}

export function ActivationView({
  license,
  isDark,
  onToggleTheme,
  onActivated,
}: ActivationViewProps) {
  const [keyInput, setKeyInput] = useState('');
  const [serverUrl, setServerUrl] = useState(license.serverUrl || 'https://license.marchecker.app');
  const [showServerConfig, setShowServerConfig] = useState(false);
  const [busy, setBusy] = useState(false);
  const [checking, setChecking] = useState(false);
  const [feedback, setFeedback] = useState<{ type: 'ok' | 'err'; text: string } | null>(null);

  const meta = statusMeta(license.status);
  const keyComplete = /^MC-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}-[A-Z0-9]{4}$/.test(keyInput);

  const handleActivate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!keyComplete) {
      setFeedback({ type: 'err', text: 'Please enter a key in format MC-XXXX-XXXX-XXXX-XXXX.' });
      return;
    }
    setBusy(true);
    setFeedback(null);
    try {
      const next = await api.activateLicense(keyInput, serverUrl.trim());
      setFeedback({ type: 'ok', text: next.message || 'License activated successfully.' });
      onActivated(next);
    } catch (err) {
      setFeedback({ type: 'err', text: err instanceof Error ? err.message : String(err) });
    } finally {
      setBusy(false);
    }
  };

  const handleRecheck = async () => {
    setChecking(true);
    setFeedback(null);
    try {
      const next = await api.validateLicense();
      onActivated(next);
      setFeedback({ type: next.allowed ? 'ok' : 'err', text: next.message });
    } catch (err) {
      setFeedback({ type: 'err', text: err instanceof Error ? err.message : String(err) });
    } finally {
      setChecking(false);
    }
  };

  return (
    <div className="app-shell flex h-screen w-screen flex-col overflow-hidden">
      {/* Frameless drag bar */}
      <header className="wails-drag flex h-[48px] shrink-0 items-center justify-end px-3">
        <div className="wails-no-drag flex items-center gap-1">
          <button
            type="button"
            onClick={onToggleTheme}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]"
            title="Toggle theme"
          >
            {isDark ? <Sun size={15} /> : <Moon size={15} />}
          </button>
          <button
            type="button"
            onClick={() => api.windowMinimize()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]"
          >
            <Minus size={14} />
          </button>
          <button
            type="button"
            onClick={() => api.windowToggleMaximize()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-[var(--bg-hover)]"
          >
            <Square size={11.5} />
          </button>
          <button
            type="button"
            onClick={() => api.windowClose()}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-secondary)] hover:bg-rose-500 hover:text-white"
          >
            <X size={14} />
          </button>
        </div>
      </header>

      <div className="flex flex-1 items-center justify-center p-6">
        <div className="surface-card animate-fade-in w-full max-w-[460px] rounded-3xl p-7">
          {/* Logo & Title */}
          <div className="flex flex-col items-center text-center">
            <MarcheckerLogo size={54} />
            <h1 className="mt-4 text-[20px] font-bold tracking-[0.04em] text-[var(--text-primary)]">
              MARCHECKER
            </h1>
            <p className="mt-1 text-[13px] text-[var(--text-muted)]">
              Activate your desktop license to unlock local cookie tools.
            </p>
          </div>

          {/* Current License Status Pill */}
          <div className={`mt-5 flex items-start gap-2.5 rounded-xl border px-3.5 py-2.5 text-[12.5px] ${meta.cls}`}>
            <span className="mt-0.5 shrink-0">{meta.icon}</span>
            <div className="min-w-0 flex-1">
              <div className="font-semibold">{meta.label}</div>
              <div className="mt-0.5 text-[11.5px] opacity-90">{license.message}</div>
            </div>
          </div>

          {!license.configured && (
            <div className="mt-3 rounded-xl border border-amber-500/30 bg-amber-500/10 px-3.5 py-2 text-[11.5px] text-amber-800 dark:text-amber-200">
              Note: This binary was built without an embedded Ed25519 public key. Rebuild with your License Server public key via <span className="font-mono">-ldflags</span> before distributing.
            </div>
          )}

          {/* Activation Form */}
          <form onSubmit={handleActivate} className="mt-5 space-y-4">
            <div>
              <label className="mb-1.5 block text-[12px] font-semibold text-[var(--text-secondary)]">
                License key
              </label>
              <div className="relative">
                <KeyRound
                  size={15}
                  className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-[var(--text-muted)]"
                />
                <input
                  type="text"
                  value={keyInput}
                  onChange={(e) => setKeyInput(formatLicenseKeyInput(e.target.value))}
                  placeholder="MC-XXXX-XXXX-XXXX-XXXX"
                  spellCheck={false}
                  autoFocus
                  className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] py-2.5 pr-3.5 pl-10 font-mono text-[13.5px] tracking-[0.06em] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] outline-none transition focus:border-[var(--border-accent)] focus:ring-2 focus:ring-[var(--accent)]/15"
                />
              </div>
            </div>

            <div>
              <button
                type="button"
                onClick={() => setShowServerConfig((v) => !v)}
                className="text-[11.5px] font-medium text-[var(--text-muted)] hover:text-[var(--accent)]"
              >
                {showServerConfig ? 'Hide license server endpoint' : 'Configure license server endpoint'}
              </button>
              {showServerConfig && (
                <input
                  type="url"
                  value={serverUrl}
                  onChange={(e) => setServerUrl(e.target.value)}
                  placeholder="https://license.marchecker.app"
                  className="mt-2 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-2 font-mono text-[12px] text-[var(--text-primary)] outline-none focus:border-[var(--border-accent)]"
                />
              )}
            </div>

            {feedback && (
              <div
                className={`rounded-xl px-3.5 py-2 text-[12px] font-medium ${
                  feedback.type === 'ok'
                    ? 'bg-emerald-500/12 text-emerald-700 dark:text-emerald-300'
                    : 'bg-rose-500/12 text-rose-700 dark:text-rose-300'
                }`}
              >
                {feedback.text}
              </div>
            )}

            <button
              type="submit"
              disabled={busy}
              className="flex w-full items-center justify-center gap-2 rounded-xl bg-[#7c3aed] py-2.5 text-[13.5px] font-semibold text-white shadow-[0_4px_16px_rgba(124,58,237,0.3)] transition hover:bg-[#6d28d9] disabled:opacity-65"
            >
              {busy ? (
                <>
                  <Loader2 size={15} className="animate-spin" />
                  <span>Activating...</span>
                </>
              ) : (
                <span>Activate</span>
              )}
            </button>

            {license.activated && (
              <button
                type="button"
                disabled={checking}
                onClick={handleRecheck}
                className="flex w-full items-center justify-center gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] py-2 text-[12.5px] font-medium text-[var(--text-secondary)] hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
              >
                <RefreshCw size={13.5} className={checking ? 'animate-spin' : ''} />
                <span>Re-check with License Server</span>
              </button>
            )}
          </form>

          {/* Purchase Link + Device Info */}
          <div className="mt-5 flex items-center justify-between border-t border-[var(--border-subtle)] pt-4 text-[12px]">
            <button
              type="button"
              onClick={() => api.openExternalURL(license.purchaseUrl)}
              className="inline-flex items-center gap-1.5 font-semibold text-[var(--accent)] hover:underline"
            >
              <span>Get a license</span>
              <ExternalLink size={12.5} />
            </button>

            <span
              className="inline-flex items-center gap-1 font-mono text-[10.5px] text-[var(--text-muted)]"
              title={`Installation ID: ${license.deviceId}`}
            >
              <ShieldCheck size={12} className={license.integrityOk ? 'text-emerald-500' : 'text-rose-500'} />
              {license.deviceId ? `${license.deviceId.slice(0, 8)}…` : 'init'}
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}
