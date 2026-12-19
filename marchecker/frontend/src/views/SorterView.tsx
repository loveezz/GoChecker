import React, { useEffect, useState } from 'react';
import {
  AlertTriangle,
  Check,
  ChevronDown,
  ChevronUp,
  Cookie,
  Copy,
  Download,
  FolderOpen,
  FolderTree,
  Globe,
  Play,
  Plus,
  RotateCcw,
  Trash2,
  X,
} from 'lucide-react';
import { Checkbox, PillTab, SegmentedControl } from '../components/Controls';
import { FolderDropzone } from '../components/FolderDropzone';
import { api } from '../lib/api';
import { formatBytes } from '../lib/brandIcons';
import { t, type Lang } from '../lib/i18n';
import type {
  FolderInspection,
  MatchMode,
  SorterAction,
  SorterApplyResult,
  SorterMode,
  SorterPlan,
  SorterRuleGroup,
} from '../types/api';

interface SorterViewProps {
  sourceFolder: string;
  inspection: FolderInspection | null;
  inspecting: boolean;
  onBrowseFolder: () => void;
  onClearFolder: () => void;
  onRefreshFolder: () => void;
  onDropPath: (path: string) => void;
  onNotify: (type: 'success' | 'error' | 'info', msg: string) => void;
  lang: Lang;
}

export function SorterView({
  sourceFolder,
  inspection,
  inspecting,
  onBrowseFolder,
  onClearFolder,
  onRefreshFolder,
  onDropPath,
  onNotify,
  lang,
}: SorterViewProps) {
  const [mode, setMode] = useState<SorterMode>('rules');
  const [action, setAction] = useState<SorterAction>('copy');
  const [outputRoot, setOutputRoot] = useState('');
  const [groups, setGroups] = useState<SorterRuleGroup[]>([]);
  const [expanded, setExpanded] = useState<Record<string, boolean>>({});
  const [autoSaved, setAutoSaved] = useState(true);
  const [building, setBuilding] = useState(false);
  const [applying, setApplying] = useState(false);
  const [plan, setPlan] = useState<SorterPlan | null>(null);
  const [lastResult, setLastResult] = useState<SorterApplyResult | null>(null);

  useEffect(() => {
    api
      .getSorterRules()
      .then((loaded) => {
        setGroups(loaded);
        const exp: Record<string, boolean> = {};
        loaded.forEach((g) => {
          exp[g.id] = true;
        });
        setExpanded(exp);
      })
      .catch(() => {});
  }, []);

  const persistGroups = (next: SorterRuleGroup[]) => {
    setGroups(next);
    setAutoSaved(false);
    api
      .saveSorterRules(next)
      .then(() => setAutoSaved(true))
      .catch(() => onNotify('error', 'Failed to save sorter rules'));
  };

  const addGroup = () => {
    const idx = groups.length + 1;
    const id = `group-${Date.now()}`;
    const g: SorterRuleGroup = {
      id,
      name: `Cookie Group #${idx}`,
      enabled: true,
      rules: [{ domain: '', domainMode: 'contains', cookieName: '', nameMode: 'contains' }],
      validOnly: false,
      unexpiredOnly: false,
      exportNetscape: true,
      exportJSON: false,
      outputPath: `results_sorter/Cookies_Group_${idx}/`,
      sortOrder: groups.length,
    };
    setExpanded((prev) => ({ ...prev, [id]: true }));
    persistGroups([...groups, g]);
  };

  const updateGroup = (id: string, patch: Partial<SorterRuleGroup>) => {
    persistGroups(groups.map((g) => (g.id === id ? { ...g, ...patch } : g)));
  };

  const removeGroup = (id: string) => {
    persistGroups(groups.filter((g) => g.id !== id));
  };

  const addRule = (groupId: string) => {
    persistGroups(
      groups.map((g) =>
        g.id === groupId
          ? {
              ...g,
              rules: [
                ...g.rules,
                { domain: '', domainMode: 'contains', cookieName: '', nameMode: 'contains' },
              ],
            }
          : g,
      ),
    );
  };

  const updateRule = (
    groupId: string,
    index: number,
    patch: Partial<{ domain: string; domainMode: MatchMode; cookieName: string; nameMode: MatchMode }>,
  ) => {
    persistGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        const rules = g.rules.map((r, i) => (i === index ? { ...r, ...patch } : r));
        return { ...g, rules };
      }),
    );
  };

  const removeRule = (groupId: string, index: number) => {
    persistGroups(
      groups.map((g) => {
        if (g.id !== groupId) return g;
        return { ...g, rules: g.rules.filter((_, i) => i !== index) };
      }),
    );
  };

  const pickOutputFolder = async () => {
    try {
      const picked = await api.browseFolder('Select sorter output folder');
      if (picked) setOutputRoot(picked);
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const pickGroupOutput = async (groupId: string) => {
    try {
      const picked = await api.browseFolder('Select group output folder');
      if (picked) updateGroup(groupId, { outputPath: picked });
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const handlePreview = async () => {
    if (!sourceFolder) return;
    setBuilding(true);
    setLastResult(null);
    try {
      const p = await api.previewSort({
        sourceFolder,
        outputRoot,
        mode,
        action,
        ruleGroups: groups,
      });
      setPlan(p);
    } catch (e) {
      onNotify('error', String(e));
    } finally {
      setBuilding(false);
    }
  };

  const handleConfirmApply = async () => {
    if (!plan) return;
    setApplying(true);
    try {
      const res = await api.applySort(plan);
      setLastResult(res);
      setPlan(null);
      onNotify('success', `Sorted ${res.succeeded} files (${res.failed} failed).`);
    } catch (e) {
      onNotify('error', String(e));
    } finally {
      setApplying(false);
    }
  };

  const handleExport = async (format: 'json' | 'csv') => {
    if (!plan) {
      onNotify('info', 'Run Preview first to generate a sorting plan to export.');
      return;
    }
    try {
      const saved = await api.exportSortPlan(plan, format);
      if (saved) onNotify('success', `Exported plan to ${saved}`);
    } catch (e) {
      onNotify('error', String(e));
    }
  };

  const canRun = Boolean(sourceFolder && inspection?.readable && inspection?.allowedByPolicy) && !building;

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex-1 overflow-y-auto px-6 pt-4 pb-6">
        {/* Sub-tabs & utility strip (matches reference Sorter screen!) */}
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <PillTab
              active={mode === 'rules'}
              icon={<Cookie size={13.5} />}
              label={`${t(lang, 'cookieRules')} (${groups.length})`}
              onClick={() => setMode('rules')}
            />
            <PillTab
              active={mode === 'category'}
              icon={<FolderTree size={13.5} />}
              label={t(lang, 'byCategory')}
              onClick={() => setMode('category')}
            />
            <PillTab
              active={mode === 'domain'}
              icon={<Globe size={13.5} />}
              label={t(lang, 'byDomain')}
              onClick={() => setMode('domain')}
            />
            <PillTab
              active={mode === 'duplicates'}
              icon={<Copy size={13.5} />}
              label={t(lang, 'duplicates')}
              onClick={() => setMode('duplicates')}
            />
          </div>

          <div className="flex items-center gap-3 text-[12px]">
            <span className="inline-flex items-center gap-1 font-medium text-emerald-600 dark:text-emerald-400">
              <Check size={13} />
              {autoSaved ? t(lang, 'autoSaved') : 'Saving...'}
            </span>
            {mode === 'rules' && (
              <button
                type="button"
                onClick={() => persistGroups([])}
                className="inline-flex items-center gap-1 text-[var(--text-secondary)] hover:text-rose-500"
              >
                <RotateCcw size={12.5} />
                {t(lang, 'clearAll')}
              </button>
            )}
          </div>
        </div>

        <div className="space-y-4">
          {/* Source folder dropzone */}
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

          {/* Output folder & safe copy/move bar */}
          <div className="surface-card flex flex-wrap items-center justify-between gap-4 rounded-2xl px-4 py-3">
            <div className="flex min-w-[260px] flex-1 items-center gap-2.5">
              <span className="shrink-0 text-[12px] font-semibold text-[var(--text-secondary)]">
                {t(lang, 'outputFolder')}:
              </span>
              <input
                type="text"
                value={outputRoot}
                onChange={(e) => setOutputRoot(e.target.value)}
                placeholder="Default: <source>_sorted"
                className="min-w-0 flex-1 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 font-mono text-[12px] text-[var(--text-primary)] outline-none focus:border-[var(--border-accent)]"
              />
              <button
                type="button"
                onClick={pickOutputFolder}
                className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] text-[var(--text-secondary)] hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
                title={t(lang, 'browse')}
              >
                <FolderOpen size={14} />
              </button>
            </div>

            <div className="flex items-center gap-2.5">
              <span className="text-[12px] font-medium text-[var(--text-muted)]">{t(lang, 'actionMode')}:</span>
              <SegmentedControl<SorterAction>
                value={action}
                onChange={setAction}
                options={[
                  { value: 'copy', label: t(lang, 'copySafe') },
                  { value: 'move', label: t(lang, 'moveConfirm') },
                ]}
              />
            </div>
          </div>

          {/* Mode Body */}
          {mode === 'rules' ? (
            <div className="space-y-3">
              <div className="flex items-center justify-between">
                <p className="text-[12.5px] text-[var(--text-muted)]">
                  Organize Netscape, JSON, TXT or SQLite files by matching domain and cookie name rules.
                </p>
                <button
                  type="button"
                  onClick={addGroup}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-[#7c3aed] px-3.5 py-2 text-[12.5px] font-semibold text-white shadow-[0_3px_12px_rgba(124,58,237,0.28)] transition hover:bg-[#6d28d9]"
                >
                  <Plus size={14} />
                  {t(lang, 'addCookieGroup')}
                </button>
              </div>

              {groups.length === 0 ? (
                <div className="surface-card rounded-2xl border-dashed py-12 text-center text-[13px] text-[var(--text-muted)]">
                  No rule groups yet. Click “{t(lang, 'addCookieGroup')}” to create one.
                </div>
              ) : (
                groups.map((group) => {
                  const isOpen = expanded[group.id] ?? true;
                  return (
                    <div key={group.id} className="surface-card rounded-2xl p-4">
                      <div className="flex items-center justify-between gap-3">
                        <div className="flex items-center gap-2.5">
                          <span className="flex h-7 w-7 items-center justify-center rounded-lg bg-[var(--bg-pill-active)] text-[var(--accent)]">
                            <Cookie size={14} />
                          </span>
                          <input
                            type="text"
                            value={group.name}
                            onChange={(e) => updateGroup(group.id, { name: e.target.value })}
                            className="bg-transparent text-[14px] font-semibold text-[var(--text-primary)] outline-none focus:underline"
                          />
                        </div>

                        <div className="flex items-center gap-1.5">
                          <button
                            type="button"
                            onClick={() => removeGroup(group.id)}
                            className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                            title={t(lang, 'delete')}
                          >
                            <Trash2 size={14} />
                          </button>
                          <button
                            type="button"
                            onClick={() => setExpanded((prev) => ({ ...prev, [group.id]: !isOpen }))}
                            className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-muted)] hover:bg-[var(--bg-hover)]"
                          >
                            {isOpen ? <ChevronUp size={15} /> : <ChevronDown size={15} />}
                          </button>
                        </div>
                      </div>

                      {isOpen && (
                        <div className="mt-4 space-y-3.5">
                          <div className="flex items-center justify-between">
                            <span className="text-[12px] font-semibold text-[var(--text-secondary)]">
                              Cookie matching rules
                            </span>
                            <button
                              type="button"
                              onClick={() => addRule(group.id)}
                              className="inline-flex items-center gap-1 rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-2.5 py-1 text-[11.5px] font-semibold text-[var(--text-primary)] hover:border-[var(--border-accent)] hover:text-[var(--accent)]"
                            >
                              <Plus size={12} />
                              {t(lang, 'addRule')}
                            </button>
                          </div>

                          <div className="space-y-2">
                            {group.rules.map((rule, idx) => (
                              <div key={idx} className="grid grid-cols-1 gap-2 md:grid-cols-[1fr_1fr_auto]">
                                <div className="flex overflow-hidden rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)]">
                                  <input
                                    type="text"
                                    value={rule.domain}
                                    onChange={(e) => updateRule(group.id, idx, { domain: e.target.value })}
                                    placeholder="Domain (e.g. steamcommunity.com)"
                                    className="min-w-0 flex-1 bg-transparent px-3 py-2 text-[12.5px] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] outline-none"
                                  />
                                  <select
                                    value={rule.domainMode}
                                    onChange={(e) =>
                                      updateRule(group.id, idx, { domainMode: e.target.value as MatchMode })
                                    }
                                    className="border-l border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] px-2.5 text-[11.5px] font-medium text-[var(--text-secondary)] outline-none"
                                  >
                                    <option value="contains">Contains</option>
                                    <option value="equals">Equals</option>
                                    <option value="suffix">Suffix</option>
                                  </select>
                                </div>

                                <div className="flex overflow-hidden rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)]">
                                  <input
                                    type="text"
                                    value={rule.cookieName}
                                    onChange={(e) => updateRule(group.id, idx, { cookieName: e.target.value })}
                                    placeholder="Cookie name (e.g. sessionid)"
                                    className="min-w-0 flex-1 bg-transparent px-3 py-2 text-[12.5px] text-[var(--text-primary)] placeholder:text-[var(--text-muted)] outline-none"
                                  />
                                  <select
                                    value={rule.nameMode}
                                    onChange={(e) =>
                                      updateRule(group.id, idx, { nameMode: e.target.value as MatchMode })
                                    }
                                    className="border-l border-[var(--border-subtle)] bg-[var(--bg-surface-muted)] px-2.5 text-[11.5px] font-medium text-[var(--text-secondary)] outline-none"
                                  >
                                    <option value="contains">Contains</option>
                                    <option value="equals">Equals</option>
                                    <option value="suffix">Suffix</option>
                                  </select>
                                </div>

                                <button
                                  type="button"
                                  onClick={() => removeRule(group.id, idx)}
                                  className="inline-flex h-9 w-9 items-center justify-center rounded-xl text-[var(--text-muted)] hover:bg-rose-500/10 hover:text-rose-500"
                                >
                                  <Trash2 size={14} />
                                </button>
                              </div>
                            ))}
                          </div>

                          <div className="flex flex-wrap items-center gap-5 pt-1">
                            <Checkbox
                              checked={group.validOnly}
                              onChange={(v) => updateGroup(group.id, { validOnly: v })}
                              label={t(lang, 'validOnly')}
                            />
                            <Checkbox
                              checked={group.unexpiredOnly}
                              onChange={(v) => updateGroup(group.id, { unexpiredOnly: v })}
                              label={t(lang, 'unexpiredOnly')}
                            />
                            <Checkbox
                              checked={group.exportNetscape}
                              onChange={(v) => updateGroup(group.id, { exportNetscape: v })}
                              label="Netscape"
                            />
                            <Checkbox
                              checked={group.exportJSON}
                              onChange={(v) => updateGroup(group.id, { exportJSON: v })}
                              label="JSON"
                            />
                          </div>

                          <div className="flex items-center gap-2.5 pt-1">
                            <span className="shrink-0 text-[12px] font-medium text-[var(--text-muted)]">
                              {t(lang, 'outputPath')}:
                            </span>
                            <div className="flex min-w-0 flex-1 overflow-hidden rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)]">
                              <input
                                type="text"
                                value={group.outputPath}
                                onChange={(e) => updateGroup(group.id, { outputPath: e.target.value })}
                                className="min-w-0 flex-1 bg-transparent px-3 py-1.5 font-mono text-[12px] text-[var(--text-primary)] outline-none"
                              />
                              <button
                                type="button"
                                onClick={() => pickGroupOutput(group.id)}
                                className="border-l border-[var(--border-subtle)] px-2.5 text-[var(--text-muted)] hover:bg-[var(--bg-hover)] hover:text-[var(--accent)]"
                              >
                                <FolderOpen size={14} />
                              </button>
                            </div>
                          </div>
                        </div>
                      )}
                    </div>
                  );
                })
              )}
            </div>
          ) : (
            <div className="surface-card rounded-2xl p-5">
              <h3 className="text-[14px] font-semibold text-[var(--text-primary)]">
                {mode === 'category'
                  ? t(lang, 'byCategory')
                  : mode === 'domain'
                    ? t(lang, 'byDomain')
                    : t(lang, 'duplicates')}
              </h3>
              <p className="mt-1.5 text-[12.5px] leading-relaxed text-[var(--text-secondary)]">
                {mode === 'category' &&
                  'Scans each supported cookie file read-only and proposes placing it into a subfolder named after its dominant matched service category (socials, gaming, mail, finances, etc.).'}
                {mode === 'domain' &&
                  'Analyzes normalized cookie domains in each file and proposes structured subfolders grouped by the primary domain.'}
                {mode === 'duplicates' &&
                  'Computes SHA-256 content hashes in memory to identify exact duplicate files and separate them into unique/ and duplicates/ subfolders without altering originals during preview.'}
              </p>
            </div>
          )}

          {/* Last Applied Result Summary */}
          {lastResult && (
            <div className="surface-card flex flex-wrap items-center justify-between gap-3 rounded-2xl border-emerald-500/25 p-4">
              <div className="text-[13px] text-[var(--text-primary)]">
                <span className="font-semibold text-emerald-600 dark:text-emerald-400">Completed: </span>
                {lastResult.succeeded} succeeded • {lastResult.skipped} skipped • {lastResult.failed} failed
              </div>
              <button
                type="button"
                onClick={() => api.openFolder(lastResult.outputRoot)}
                className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface-solid)] px-3 py-1.5 text-[12px] font-semibold text-[var(--text-primary)] hover:border-[var(--border-accent)]"
              >
                <FolderOpen size={13} />
                {t(lang, 'openResults')}
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Sticky Footer */}
      <footer className="flex shrink-0 items-center justify-between gap-4 border-t border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 py-3 backdrop-blur-md">
        <span className="text-[13px] font-medium text-[var(--text-secondary)]">
          {sourceFolder
            ? `Mode: ${mode} • ${action === 'copy' ? t(lang, 'copySafe') : t(lang, 'moveConfirm')} (confirmation required)`
            : t(lang, 'selectFolderToContinue')}
        </span>

        <button
          type="button"
          disabled={!canRun}
          onClick={handlePreview}
          className={`inline-flex shrink-0 items-center gap-2 rounded-xl px-5 py-2.5 text-[13px] font-semibold text-white shadow-sm transition-all ${
            canRun
              ? 'bg-[#7c3aed] hover:bg-[#6d28d9] shadow-[0_4px_14px_rgba(124,58,237,0.28)]'
              : 'cursor-not-allowed bg-[var(--accent-btn)] opacity-85'
          }`}
        >
          <Play size={13} fill="currentColor" />
          <span>{building ? 'Scanning...' : t(lang, 'startSorter')}</span>
        </button>
      </footer>

      {/* Mandatory Preview & Confirmation Modal */}
      {plan && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-5 backdrop-blur-[2px]">
          <div className="animate-fade-in flex max-h-[86vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-[var(--border-strong)] bg-[var(--bg-surface-solid)] shadow-2xl">
            <div className="flex items-start justify-between gap-4 border-b border-[var(--border-subtle)] px-5 py-4">
              <div>
                <h3 className="text-[15.5px] font-semibold text-[var(--text-primary)]">
                  {t(lang, 'confirmApplyTitle')}
                </h3>
                <p className="mt-0.5 text-[12.5px] text-[var(--text-muted)]">
                  {t(lang, 'confirmApplyBody')}
                </p>
              </div>
              <button
                type="button"
                onClick={() => setPlan(null)}
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[var(--text-muted)] hover:bg-[var(--bg-hover)]"
              >
                <X size={16} />
              </button>
            </div>

            <div className="space-y-3 overflow-y-auto px-5 py-4">
              <div className="flex flex-wrap gap-2 text-[12px]">
                <span className="rounded-lg bg-[var(--bg-surface-muted)] px-2.5 py-1 font-medium text-[var(--text-primary)]">
                  Files scanned: {plan.totalFiles}
                </span>
                <span className="rounded-lg bg-[var(--bg-pill-active)] px-2.5 py-1 font-semibold text-[var(--accent)]">
                  Planned ops: {plan.operations.length}
                </span>
                <span className="rounded-lg bg-sky-500/12 px-2.5 py-1 font-medium text-sky-700 dark:text-sky-300">
                  Duplicates: {plan.duplicateFiles}
                </span>
                <span className="rounded-lg bg-[var(--bg-surface-muted)] px-2.5 py-1 font-mono text-[11px] text-[var(--text-secondary)]">
                  → {plan.outputRoot}
                </span>
              </div>

              {plan.warnings.length > 0 && (
                <div className="space-y-1 rounded-xl border border-amber-500/25 bg-amber-500/8 px-3.5 py-2.5 text-[12px] text-amber-700 dark:text-amber-300">
                  {plan.warnings.map((w, i) => (
                    <div key={i} className="flex items-center gap-2">
                      <AlertTriangle size={13} className="shrink-0" />
                      <span>{w}</span>
                    </div>
                  ))}
                </div>
              )}

              <div className="max-h-[320px] overflow-auto rounded-xl border border-[var(--border-subtle)]">
                <table className="w-full border-collapse text-left text-[12px]">
                  <thead className="sticky top-0 bg-[var(--bg-surface-muted)] text-[11px] font-semibold uppercase text-[var(--text-muted)]">
                    <tr>
                      <th className="px-3 py-2">Source</th>
                      <th className="px-3 py-2">Target</th>
                      <th className="px-3 py-2">Format</th>
                      <th className="px-3 py-2">Size</th>
                      <th className="px-3 py-2">Reason</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-[var(--border-subtle)]">
                    {plan.operations.slice(0, 300).map((op) => (
                      <tr key={op.id} className="hover:bg-[var(--bg-hover)]">
                        <td className="px-3 py-2 font-mono text-[11px] text-[var(--text-primary)]">{op.sourceRel}</td>
                        <td className="px-3 py-2 font-mono text-[11px] text-[var(--accent)]">{op.targetRel}</td>
                        <td className="px-3 py-2 uppercase text-[10.5px] font-semibold text-[var(--text-secondary)]">
                          {op.format}
                        </td>
                        <td className="px-3 py-2 text-[11px] text-[var(--text-muted)]">{formatBytes(op.sizeBytes)}</td>
                        <td className="px-3 py-2 text-[11.5px] text-[var(--text-secondary)]">{op.reason}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--border-subtle)] px-5 py-3.5">
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => handleExport('json')}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2 text-[12px] font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                >
                  <Download size={13} />
                  JSON
                </button>
                <button
                  type="button"
                  onClick={() => handleExport('csv')}
                  className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2 text-[12px] font-medium text-[var(--text-secondary)] hover:text-[var(--text-primary)]"
                >
                  <Download size={13} />
                  CSV
                </button>
              </div>

              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => setPlan(null)}
                  className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-4 py-2 text-[12.5px] font-medium text-[var(--text-secondary)]"
                >
                  {t(lang, 'cancel')}
                </button>
                <button
                  type="button"
                  disabled={applying || plan.operations.length === 0}
                  onClick={handleConfirmApply}
                  className={`rounded-xl px-4 py-2 text-[12.5px] font-semibold text-white transition hover:opacity-90 disabled:opacity-50 ${
                    plan.action === 'move' ? 'bg-amber-600' : 'bg-[#7c3aed]'
                  }`}
                >
                  {applying ? 'Applying...' : `${t(lang, 'confirmExecute')} (${plan.operations.length})`}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
