import React from 'react';
import { SlidersHorizontal } from 'lucide-react';
import { ServiceIconBadge } from '../lib/brandIcons';
import type { Lang } from '../lib/i18n';
import type { Service } from '../types/api';

interface ServiceCardProps {
  service: Service;
  selected: boolean;
  onToggle: (id: string) => void;
  onOpenSettings: (service: Service) => void;
  lang: Lang;
}

export function ServiceCard({
  service,
  selected,
  onToggle,
  onOpenSettings,
  lang,
}: ServiceCardProps) {
  const desc = lang === 'ru' ? service.descriptionRu : service.description;

  return (
    <div
      role="checkbox"
      aria-checked={selected}
      tabIndex={0}
      onClick={() => onToggle(service.id)}
      onKeyDown={(e) => {
        if (e.key === ' ' || e.key === 'Enter') {
          e.preventDefault();
          onToggle(service.id);
        }
      }}
      className={`group relative flex cursor-pointer items-start gap-2.5 rounded-xl border p-3 transition-all duration-150 ${
        selected
          ? 'border-[var(--border-accent)] bg-[var(--bg-pill-active)]/60 shadow-[0_2px_10px_rgba(124,58,237,0.08)]'
          : 'border-[var(--border-subtle)] bg-[var(--bg-surface-solid)]/80 hover:border-[var(--border-strong)] hover:bg-[var(--bg-surface-solid)]'
      }`}
    >
      {/* Checkbox */}
      <span
        className={`mt-0.5 inline-flex h-[15px] w-[15px] shrink-0 items-center justify-center rounded-[5px] border transition-all duration-150 ${
          selected
            ? 'border-[var(--accent)] bg-[var(--accent)] text-white'
            : 'border-[var(--border-strong)] bg-transparent group-hover:border-[var(--border-accent)]'
        }`}
      >
        {selected && (
          <svg width="9" height="9" viewBox="0 0 12 12" fill="none">
            <path d="M2.5 6.2L4.9 8.6L9.6 3.6" stroke="currentColor" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        )}
      </span>

      {/* Content */}
      <div className="min-w-0 flex-1 pr-5">
        <div className="flex items-center gap-2">
          <ServiceIconBadge iconKey={service.iconKey} accentColor={service.accentColor} />
          <span className="truncate text-[13px] font-semibold text-[var(--text-primary)]">
            {service.name}
          </span>
        </div>
        <p className="mt-1.5 line-clamp-2 text-[11.5px] leading-[1.45] text-[var(--text-muted)]">
          {desc}
        </p>
      </div>

      {/* Settings button */}
      {(service.hasSettings || service.customDomains.length > 0 || service.requiredCookies.length > 0) && (
        <button
          type="button"
          onClick={(e) => {
            e.stopPropagation();
            onOpenSettings(service);
          }}
          className={`absolute top-2.5 right-2 inline-flex h-6 w-6 items-center justify-center rounded-md text-[var(--text-muted)] transition-colors hover:bg-[var(--bg-hover)] hover:text-[var(--accent)] ${
            service.customDomains.length > 0 || service.requiredCookies.length > 0
              ? 'text-[var(--accent)]'
              : ''
          }`}
          title="Service analysis options"
        >
          <SlidersHorizontal size={13} strokeWidth={1.85} />
        </button>
      )}
    </div>
  );
}
