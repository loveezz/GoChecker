import React, { useMemo, useState } from 'react';
import {
  BarChart3,
  CheckSquare,
  Play,
  Search,
  Square,
  SquareDot,
  Zap,
} from 'lucide-react';
import { Checkbox, PillTab } from '../components/Controls';
import { FolderDropzone } from '../components/FolderDropzone';
import { ProgressPanel } from '../components/ProgressPanel';
import { ServiceCard } from '../components/ServiceCard';
import { ServiceSettingsModal } from '../components/ServiceSettingsModal';
import { DynamicIcon } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type {
  Category,
  CheckProgress,
  FolderInspection,
  Service,
  ServiceSettingsUpdate,
  SessionDetail,
} from '../types/api';

interface CheckerViewProps {
  subTab: 'checker' | 'results';
  onSubTabChange: (tab: 'checker' | 'results') => void;
  categories: Category[];
  services: Service[];
  selectedServiceIds: Set<string>;
  onToggleService: (id: string) => void;
  onSelectAllVisible: (ids: string[]) => void;
  onClearSelection: () => void;
  onUpdateServiceSettings: (u: ServiceSettingsUpdate) => Promise<void>;
  sourceFolder: string;
  inspection: FolderInspection | null;
  inspecting: boolean;
  onBrowseFolder: () => void;
  onClearFolder: () => void;
  onRefreshFolder: () => void;
  onDropPath: (path: string) => void;
  isChecking: boolean;
  progress: CheckProgress | null;
  lastDetail: SessionDetail | null;
  onStartCheck: (selectedCategories: string[]) => void;
  onCancelCheck: () => void;
  lang: Lang;
}

export function CheckerView({
  subTab,
  onSubTabChange,
  categories,
  services,
  selectedServiceIds,
  onToggleService,
  onSelectAllVisible,
  onClearSelection,
  onUpdateServiceSettings,
  sourceFolder,
  inspection,
  inspecting,
  onBrowseFolder,
  onClearFolder,
  onRefreshFolder,
  onDropPath,
  isChecking,
  progress,
  lastDetail,
  onStartCheck,
  onCancelCheck,
  lang,
}: CheckerViewProps) {
  const [activeCat, setActiveCat] = useState<string>('all');
  const [search, setSearch] = useState('');
  const [editingService, setEditingService] = useState<Service | null>(null);

  const visibleServices = useMemo(() => {
    const q = search.trim().toLowerCase();
    return services.filter((s) => {
      if (activeCat !== 'all' && s.categoryId !== activeCat) return false;
      if (q) {
        const hay = `${s.name} ${s.description} ${s.descriptionRu} ${s.domains.join(' ')}`.toLowerCase();
        return hay.includes(q);
      }
      return true;
    });
  }, [services, activeCat, search]);

  const allVisibleSelected =
    visibleServices.length > 0 && visibleServices.every((s) => selectedServiceIds.has(s.id));

  const folderReady = Boolean(sourceFolder && inspection?.readable && inspection?.allowedByPolicy);
  const canStart = folderReady && selectedServiceIds.size > 0 && !isChecking;

  const selectedCategoryIds = useMemo(() => {
    const cats = new Set<string>();
    for (const s of services) {
      if (selectedServiceIds.has(s.id)) cats.add(s.categoryId);
    }
    return Array.from(cats);
  }, [services, selectedServiceIds]);

  const footerMessage = () => {
    if (isChecking && progress) {
      return `${t(lang, 'checkingInProgress')} ${progress.filesProcessed}/${progress.filesTotal} • ${progress.recordsFound.toLocaleString()} cookies`;
    }
    if (!sourceFolder) return t(lang, 'selectFolderToContinue');
    if (!inspection?.readable || !inspection?.allowedByPolicy) {
      return inspection?.error || t(lang, 'unreadable');
    }
    if (selectedServiceIds.size === 0) return t(lang, 'selectServiceToContinue');
    return `${t(lang, 'readyPrefix')} ${inspection.supportedFiles} ${t(lang, 'filesFound')} • ${selectedServiceIds.size} / ${services.length} ${t(lang, 'selected')}`;
  };

  return (
    <div className="flex h-full min-h-0 flex-col">
      {/* Scrollable Workspace Area */}
      <div className="flex-1 overflow-y-auto px-6 pt-4 pb-6">
        {/* Sub-tabs */}
        <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
          <div className="flex items-center gap-2">
            <PillTab
              active={subTab === 'checker'}
              icon={<Zap size={13.5} strokeWidth={2} />}
              label={t(lang, 'cookieChecker')}
              onClick={() => onSubTabChange('checker')}
            />
            <PillTab
              active={subTab === 'results'}
              icon={<BarChart3 size={13.5} strokeWidth={2} />}
              label={t(lang, 'analysisResults')}
              badge={lastDetail ? lastDetail.session.recordsFound : undefined}
              onClick={() => onSubTabChange('results')}
            />
          </div>
        </div>

        {subTab === 'results' ? (
          <ProgressPanel
            progress={progress}
            detail={lastDetail}
            isChecking={isChecking}
            lang={lang}
          />
        ) : (
          <div className="space-y-4">
            {/* Folder Dropzone */}
            <FolderDropzone
              folder={sourceFolder}
              inspection={inspection}
              loading={inspecting}
              onBrowse={onBrowseFolder}
              onClear={onClearFolder}
              onRefresh={onRefreshFolder}
              onDropPath={onDropPath}
              lang={lang}
            />

            {/* Categories + Search + Services Card */}
            <div className="surface-card rounded-2xl p-4">
              {/* Category Pills */}
              <div className="flex flex-wrap gap-2">
                {categories.map((cat) => {
                  const active = activeCat === cat.id;
                  const label = lang === 'ru' ? cat.nameRu : cat.name;
                  const badge =
                    cat.id === 'all'
                      ? `${selectedServiceIds.size} / ${services.length}`
                      : undefined;
                  return (
                    <PillTab
                      key={cat.id}
                      active={active}
                      icon={<DynamicIcon name={cat.icon} size={13.5} strokeWidth={1.9} />}
                      label={label}
                      badge={badge}
                      onClick={() => setActiveCat(cat.id)}
                    />
                  );
                })}
              </div>

              {/* Search & Select All Toolbar */}
              <div className="mt-4 flex flex-wrap items-center justify-between gap-3">
                <div className="relative min-w-[240px] max-w-md flex-1">
                  <Search
                    size={15}
                    className="pointer-events-none absolute top-1/2 left-3.5 -translate-y-1/2 text-[var(--text-muted)]"
                  />
                  <input
                    type="text"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder={t(lang, 'searchServices')}
                    className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] py-2 pr-3 pl-9.5 text-[13px] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] outline-none transition focus:border-[var(--border-accent)] focus:ring-2 focus:ring-[var(--accent)]/10"
                  />
                </div>

                <div className="flex items-center gap-2">
                  {selectedServiceIds.size > 0 && (
                    <button
                      type="button"
                      onClick={onClearSelection}
                      className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-2 text-[12px] font-medium text-[var(--text-secondary)] transition hover:border-rose-400/40 hover:text-rose-500"
                    >
                      {t(lang, 'clearSelection')} ({selectedServiceIds.size})
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => {
                      if (allVisibleSelected) {
                        onClearSelection();
                      } else {
                        onSelectAllVisible(visibleServices.map((s) => s.id));
                      }
                    }}
                    className="inline-flex items-center gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3.5 py-2 text-[12.5px] font-semibold text-[var(--text-primary)] shadow-[var(--shadow-pill)] transition hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
                  >
                    {allVisibleSelected ? (
                      <CheckSquare size={14} className="text-[var(--accent)]" />
                    ) : (
                      <Square size={14} className="text-[var(--text-muted)]" />
                    )}
                    <span>{t(lang, 'selectAll')}</span>
                  </button>
                </div>
              </div>

              {/* Hidden accessibility helper count */}
              <div className="mt-3 flex items-center justify-between text-[11.5px] text-[var(--text-muted)]">
                <span>
                  {visibleServices.length} / {services.length} {t(lang, 'servicesCount')}
                </span>
                <span className="hidden items-center gap-1.5 sm:inline-flex">
                  <Checkbox
                    checked={allVisibleSelected}
                    onChange={(next) =>
                      next ? onSelectAllVisible(visibleServices.map((s) => s.id)) : onClearSelection()
                    }
                    label={`${selectedServiceIds.size} ${t(lang, 'selected')}`}
                  />
                </span>
              </div>

              {/* Services Grid */}
              {visibleServices.length === 0 ? (
                <div className="mt-4 rounded-xl border border-dashed border-[var(--border-strong)] py-12 text-center text-[13px] text-[var(--text-muted)]">
                  {t(lang, 'noServicesMatch')}
                </div>
              ) : (
                <div className="mt-3 grid grid-cols-2 gap-3 lg:grid-cols-3 xl:grid-cols-4">
                  {visibleServices.map((service) => (
                    <ServiceCard
                      key={service.id}
                      service={service}
                      selected={selectedServiceIds.has(service.id)}
                      onToggle={onToggleService}
                      onOpenSettings={setEditingService}
                      lang={lang}
                    />
                  ))}
                </div>
              )}
            </div>
          </div>
        )}
      </div>

      {/* Bottom Sticky Action Bar */}
      <footer className="flex shrink-0 items-center justify-between gap-4 border-t border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-3 backdrop-blur-md">
        <div className="flex min-w-0 flex-1 items-center gap-3">
          {isChecking && progress ? (
            <div className="flex w-full max-w-md items-center gap-3">
              <div className="h-2 flex-1 overflow-hidden rounded-full bg-[var(--bg-surface-muted)]">
                <div
                  className="h-full rounded-full bg-gradient-to-r from-violet-500 to-purple-600 transition-all duration-200"
                  style={{ width: `${Math.min(100, Math.max(4, progress.percent))}%` }}
                />
              </div>
              <span className="truncate text-[12px] font-medium text-[var(--text-secondary)]">
                {footerMessage()}
              </span>
            </div>
          ) : (
            <span className="truncate text-[13px] font-medium text-[var(--text-secondary)]">
              {footerMessage()}
            </span>
          )}
        </div>

        {isChecking ? (
          <button
            type="button"
            onClick={onCancelCheck}
            className="inline-flex shrink-0 items-center gap-2 rounded-xl bg-rose-600 px-5 py-2.5 text-[13px] font-semibold text-white shadow-sm transition hover:bg-rose-700"
          >
            <SquareDot size={14} />
            <span>{t(lang, 'cancelCheck')}</span>
          </button>
        ) : (
          <button
            type="button"
            disabled={!canStart}
            onClick={() => onStartCheck(selectedCategoryIds)}
            className={`inline-flex shrink-0 items-center gap-2 rounded-xl px-5 py-2.5 text-[13px] font-semibold text-white shadow-sm transition-all ${
              canStart
                ? 'bg-[#7c3aed] hover:bg-[#6d28d9] shadow-[0_4px_14px_rgba(124,58,237,0.28)]'
                : 'cursor-not-allowed bg-[var(--accent-btn)] opacity-85'
            }`}
          >
            <Play size={13} fill="currentColor" />
            <span>{t(lang, 'startCheck')}</span>
          </button>
        )}
      </footer>

      <ServiceSettingsModal
        service={editingService}
        onClose={() => setEditingService(null)}
        onSave={onUpdateServiceSettings}
        lang={lang}
      />
    </div>
  );
}
