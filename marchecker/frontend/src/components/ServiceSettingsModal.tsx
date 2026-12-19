import React, { useEffect, useState } from 'react';
import { X } from 'lucide-react';
import { ServiceIconBadge } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type { Service, ServiceSettingsUpdate } from '../types/api';
import { Stepper } from './Controls';

interface ServiceSettingsModalProps {
  service: Service | null;
  onClose: () => void;
  onSave: (update: ServiceSettingsUpdate) => Promise<void>;
  lang: Lang;
}

export function ServiceSettingsModal({ service, onClose, onSave, lang }: ServiceSettingsModalProps) {
  const [customDomains, setCustomDomains] = useState('');
  const [requiredCookies, setRequiredCookies] = useState('');
  const [warnDays, setWarnDays] = useState(7);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    if (service) {
      setCustomDomains((service.customDomains || []).join(', '));
      setRequiredCookies((service.requiredCookies || []).join(', '));
      setWarnDays(service.expiryWarnDays || 7);
    }
  }, [service]);

  if (!service) return null;

  const parseList = (s: string) =>
    s
      .split(',')
      .map((x) => x.trim())
      .filter(Boolean);

  const handleSave = async () => {
    setSaving(true);
    try {
      await onSave({
        serviceId: service.id,
        customDomains: parseList(customDomains),
        requiredCookies: parseList(requiredCookies),
        expiryWarnDays: warnDays,
      });
      onClose();
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/35 p-4 backdrop-blur-[2px]">
      <div className="animate-fade-in w-full max-w-md rounded-2xl border border-[var(--border-strong)] bg-[var(--bg-surface-solid)] p-5 shadow-2xl">
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <ServiceIconBadge iconKey={service.iconKey} accentColor={service.accentColor} size="md" />
            <div>
              <h3 className="text-[14.5px] font-semibold text-[var(--text-primary)]">{service.name}</h3>
              <p className="text-[11.5px] text-[var(--text-muted)]">{t(lang, 'serviceSettings')}</p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-muted)] hover:bg-[var(--bg-hover)] hover:text-[var(--text-primary)]"
          >
            <X size={15} />
          </button>
        </div>

        <div className="mt-4 space-y-4">
          <div className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] px-3 py-2 text-[11.5px] text-[var(--text-secondary)]">
            <span className="font-semibold">Built-in domains: </span>
            <span className="font-mono">{service.domains.join(', ')}</span>
          </div>

          <div>
            <label className="mb-1.5 block text-[12px] font-medium text-[var(--text-secondary)]">
              {t(lang, 'customDomains')}
            </label>
            <input
              type="text"
              value={customDomains}
              onChange={(e) => setCustomDomains(e.target.value)}
              placeholder="e.g. corp.example.com, login.example.net"
              className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2 text-[12.5px] text-[var(--text-primary)] outline-none transition focus:border-[var(--border-accent)]"
            />
          </div>

          <div>
            <label className="mb-1.5 block text-[12px] font-medium text-[var(--text-secondary)]">
              {t(lang, 'requiredCookies')}
            </label>
            <input
              type="text"
              value={requiredCookies}
              onChange={(e) => setRequiredCookies(e.target.value)}
              placeholder={service.cookieHints.slice(0, 3).join(', ')}
              className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2 text-[12.5px] text-[var(--text-primary)] outline-none transition focus:border-[var(--border-accent)]"
            />
          </div>

          <div className="flex items-center justify-between gap-4">
            <span className="text-[12px] font-medium text-[var(--text-secondary)]">
              {t(lang, 'expiryWarnDays')}
            </span>
            <Stepper value={warnDays} min={1} max={365} unit="d" onChange={setWarnDays} />
          </div>
        </div>

        <div className="mt-5 flex justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-4 py-2 text-[12.5px] font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
          >
            {t(lang, 'cancel')}
          </button>
          <button
            type="button"
            disabled={saving}
            onClick={handleSave}
            className="rounded-xl bg-[var(--accent)] px-4 py-2 text-[12.5px] font-semibold text-white transition hover:opacity-90 disabled:opacity-60"
          >
            {saving ? '...' : t(lang, 'save')}
          </button>
        </div>
      </div>
    </div>
  );
}
