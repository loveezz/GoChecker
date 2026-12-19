import React, { useCallback, useEffect, useRef, useState } from 'react';
import { Sidebar } from './components/Sidebar';
import { ToastStack, type ToastItem } from './components/Toast';
import { TopBar } from './components/TopBar';
import { api, isWailsRuntime, onEvent } from './lib/api';
import { t, type Lang } from './lib/i18n';
import type {
  AppSettings,
  Category,
  CheckProgress,
  FolderInspection,
  LicenseState,
  NavSection,
  Service,
  ServiceSettingsUpdate,
  Session,
  SessionDetail,
  SystemStatus,
} from './types/api';
import { ActivationView } from './views/ActivationView';
import { CheckerView } from './views/CheckerView';
import { SessionsView } from './views/SessionsView';
import { SettingsView } from './views/SettingsView';
import { SorterView } from './views/SorterView';

const DEFAULT_SETTINGS: AppSettings = {
  appearance: {
    theme: 'light',
    windowOpacity: 100,
    reducedMotion: false,
    sidebarCollapsed: false,
  },
  performance: {
    workerCount: 4,
    maxFileSizeMB: 50,
    maxRecordsPerFile: 250000,
    bufferSizeKB: 128,
    autoSaveResults: true,
    memoryLimitMB: 512,
  },
  security: {
    maskingLevel: 'standard',
    historyRetentionDays: 90,
    cleanTempOnExit: true,
    allowedSourceRoots: [],
    restrictToAllowedRoots: false,
  },
  general: {
    language: 'en',
    autoCheckUpdates: false,
    launchAtStartup: false,
    resultsBaseDir: '',
    version: '1.0.0',
  },
};

export default function App() {
  const [section, setSection] = useState<NavSection>('checker');
  const [checkerTab, setCheckerTab] = useState<'checker' | 'results'>('checker');
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);

  const [status, setStatus] = useState<SystemStatus | null>(null);
  const [license, setLicense] = useState<LicenseState | null>(null);
  const [licenseChecked, setLicenseChecked] = useState(false);
  const [settings, setSettings] = useState<AppSettings>(DEFAULT_SETTINGS);
  const [categories, setCategories] = useState<Category[]>([]);
  const [services, setServices] = useState<Service[]>([]);
  const [sessions, setSessions] = useState<Session[]>([]);
  const [selectedServiceIds, setSelectedServiceIds] = useState<Set<string>>(new Set());

  const [sourceFolder, setSourceFolder] = useState('');
  const [inspection, setInspection] = useState<FolderInspection | null>(null);
  const [inspecting, setInspecting] = useState(false);

  const [isChecking, setIsChecking] = useState(false);
  const [progress, setProgress] = useState<CheckProgress | null>(null);
  const [lastDetail, setLastDetail] = useState<SessionDetail | null>(null);

  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const toastId = useRef(1);
  const runtimeReady = isWailsRuntime();

  const notify = useCallback((type: ToastItem['type'], message: string) => {
    const id = toastId.current++;
    setToasts((prev) => [...prev.slice(-3), { id, type, message }]);
    setTimeout(() => {
      setToasts((prev) => prev.filter((item) => item.id !== id));
    }, 4200);
  }, []);

  // Resolve active dark/light mode from settings.appearance.theme.
  const [systemDark, setSystemDark] = useState(
    () => window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false,
  );
  useEffect(() => {
    const mq = window.matchMedia?.('(prefers-color-scheme: dark)');
    if (!mq) return;
    const handler = (e: MediaQueryListEvent) => setSystemDark(e.matches);
    mq.addEventListener('change', handler);
    return () => mq.removeEventListener('change', handler);
  }, []);

  const isDark =
    settings.appearance.theme === 'dark' ||
    (settings.appearance.theme === 'system' && systemDark);

  useEffect(() => {
    document.documentElement.classList.toggle('dark', isDark);
  }, [isDark]);

  useEffect(() => {
    document.documentElement.classList.toggle('reduced-motion', settings.appearance.reducedMotion);
  }, [settings.appearance.reducedMotion]);

  const loadSessions = useCallback(async () => {
    if (!runtimeReady) return;
    try {
      const list = await api.getSessions(200);
      setSessions(list);
    } catch {
      // ignore transient error
    }
  }, [runtimeReady]);

  const inspectFolder = useCallback(
    async (path: string) => {
      if (!path) return;
      setSourceFolder(path);
      setInspecting(true);
      try {
        const res = await api.inspectFolder(path);
        setInspection(res);
      } catch (e) {
        notify('error', String(e));
      } finally {
        setInspecting(false);
      }
    },
    [notify],
  );

  const loadWorkspaceData = useCallback(async () => {
    if (!runtimeReady) return;
    try {
      const [st, cfg, cats, svcs, sess] = await Promise.all([
        api.getSystemStatus(),
        api.getSettings(),
        api.getCategories(),
        api.getServices('all'),
        api.getSessions(200),
      ]);
      setStatus(st);
      setSettings(cfg);
      setSidebarCollapsed(cfg.appearance.sidebarCollapsed);
      setCategories(cats);
      setServices(svcs);
      setSessions(sess);
    } catch (e) {
      notify('error', `Failed to load backend state: ${String(e)}`);
    }
  }, [runtimeReady, notify]);

  // Initial backend bootstrap: check license BEFORE loading protected workspace data.
  useEffect(() => {
    if (!runtimeReady) {
      setLicenseChecked(true);
      return;
    }
    (async () => {
      try {
        const [lic, cfg] = await Promise.all([api.getLicenseState(), api.getSettings()]);
        setLicense(lic);
        setSettings(cfg);
        setSidebarCollapsed(cfg.appearance.sidebarCollapsed);
        if (lic.allowed) {
          await loadWorkspaceData();
        }
      } catch (e) {
        notify('error', `Initialization error: ${String(e)}`);
      } finally {
        setLicenseChecked(true);
      }
    })();
  }, [runtimeReady, loadWorkspaceData, notify]);

  // Subscribe to Wails backend events.
  useEffect(() => {
    if (!runtimeReady) return;
    const offLicense = onEvent<LicenseState>('license:updated', (st) => {
      setLicense(st);
      if (st.allowed) {
        void loadWorkspaceData();
      }
    });
    const offProgress = onEvent<CheckProgress>('checker:progress', (p) => {
      setProgress(p);
      if (p.status === 'Running') setIsChecking(true);
    });
    const offComplete = onEvent<SessionDetail>('checker:complete', (detail) => {
      setIsChecking(false);
      setLastDetail(detail);
      setCheckerTab('results');
      void loadSessions();
      if (detail.session.status === 'Cancelled') {
        notify('info', 'Analysis cancelled. Partial masked results saved.');
      } else {
        notify(
          'success',
          `Check complete: ${detail.session.recordsFound.toLocaleString()} cookies analyzed across ${detail.session.filesProcessed} files.`,
        );
      }
    });
    const offErr = onEvent<{ message: string }>('checker:error', (payload) => {
      setIsChecking(false);
      void loadSessions();
      notify('error', payload?.message || 'Check failed');
    });
    const offDrop = onEvent<{ paths: string[] }>('files:dropped', (payload) => {
      const first = payload?.paths?.[0];
      if (first) {
        void inspectFolder(first);
      }
    });
    return () => {
      offLicense();
      offProgress();
      offComplete();
      offErr();
      offDrop();
    };
  }, [runtimeReady, loadSessions, loadWorkspaceData, inspectFolder, notify]);

  const handleBrowseFolder = async () => {
    try {
      const picked = await api.browseFolder('Select cookie source folder');
      if (picked) await inspectFolder(picked);
    } catch (e) {
      notify('error', String(e));
    }
  };

  const handleToggleService = (id: string) => {
    setSelectedServiceIds((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const handleSelectAllVisible = (ids: string[]) => {
    setSelectedServiceIds((prev) => {
      const next = new Set(prev);
      ids.forEach((id) => next.add(id));
      return next;
    });
  };

  const handleUpdateServiceSettings = async (u: ServiceSettingsUpdate) => {
    try {
      await api.updateServiceSettings(u);
      const refreshed = await api.getServices('all');
      setServices(refreshed);
      notify('success', 'Service options saved.');
    } catch (e) {
      notify('error', String(e));
    }
  };

  const handleStartCheck = async (selectedCategories: string[]) => {
    if (!sourceFolder || selectedServiceIds.size === 0) return;
    try {
      setIsChecking(true);
      setProgress(null);
      setLastDetail(null);
      await api.startCheck({
        sourceFolder,
        selectedCategories,
        selectedServices: Array.from(selectedServiceIds),
      });
      setCheckerTab('results');
    } catch (e) {
      setIsChecking(false);
      notify('error', String(e));
    }
  };

  const handleCancelCheck = async () => {
    try {
      await api.cancelCheck();
    } catch (e) {
      notify('error', String(e));
    }
  };

  const handleRerunSession = async (session: Session) => {
    setSection('checker');
    await inspectFolder(session.sourceFolder);
    if (session.selectedServices?.length) {
      setSelectedServiceIds(new Set(session.selectedServices));
    }
    notify('info', 'Loaded session parameters. Press Start check to rerun.');
  };

  const handleSaveSettings = async (next: AppSettings) => {
    try {
      const saved = await api.saveSettings(next);
      setSettings(saved);
      notify('success', 'Settings saved.');
    } catch (e) {
      notify('error', String(e));
    }
  };

  const handleResetSettings = async () => {
    try {
      const def = await api.resetSettings();
      setSettings(def);
      notify('info', 'Settings reset to defaults.');
    } catch (e) {
      notify('error', String(e));
    }
  };

  const handleQuickToggleTheme = async () => {
    const nextTheme = isDark ? 'light' : 'dark';
    const next: AppSettings = {
      ...settings,
      appearance: { ...settings.appearance, theme: nextTheme },
    };
    setSettings(next);
    if (runtimeReady) {
      try {
        await api.saveSettings(next);
      } catch {
        // ignore
      }
    }
  };

  const lang: Lang = settings.general.language;

  const breadcrumb = (): [string, string] => {
    switch (section) {
      case 'checker':
        return [t(lang, 'checker'), checkerTab === 'results' ? t(lang, 'analysisResults') : t(lang, 'cookieChecker')];
      case 'sorter':
        return [t(lang, 'sorter'), t(lang, 'cookieRules')];
      case 'sessions':
        return [t(lang, 'sessions'), t(lang, 'sessionsHistory')];
      case 'settings':
        return [t(lang, 'settings'), t(lang, 'general')];
    }
  };

  const [sectionLabel, subLabel] = breadcrumb();

  // Mandatory activation gate: main workspace is inaccessible until license is verified & allowed.
  if (runtimeReady && !licenseChecked) {
    return (
      <div className="app-shell flex h-screen w-screen items-center justify-center text-[13px] text-[var(--text-muted)]">
        Verifying license...
      </div>
    );
  }

  if (runtimeReady && license && !license.allowed) {
    return (
      <ActivationView
        license={license}
        isDark={isDark}
        onToggleTheme={handleQuickToggleTheme}
        onActivated={(next) => {
          setLicense(next);
          if (next.allowed) {
            void loadWorkspaceData();
          }
        }}
      />
    );
  }

  return (
    <div
      className="app-shell flex h-screen w-screen overflow-hidden"
      style={{ opacity: settings.appearance.windowOpacity / 100 }}
    >
      <Sidebar
        active={section}
        onSelect={setSection}
        collapsed={sidebarCollapsed}
        version={settings.general.version}
        license={license}
        onCopyKey={() => notify('info', 'Copied masked license prefix.')}
        lang={lang}
      />

      <div className="flex min-w-0 flex-1 flex-col overflow-hidden">
        <TopBar
          sectionLabel={sectionLabel}
          subLabel={subLabel}
          isOnline={Boolean(status?.online)}
          isChecking={isChecking}
          isDark={isDark}
          onToggleTheme={handleQuickToggleTheme}
          onToggleSidebar={() => setSidebarCollapsed((c) => !c)}
          lang={lang}
          dbPath={status?.databasePath}
        />

        {!runtimeReady && (
          <div className="mx-6 mt-3 rounded-xl border border-amber-500/30 bg-amber-500/10 px-4 py-2 text-[12px] text-amber-800 dark:text-amber-200">
            Desktop Wails backend bridge not detected. Build and run the Marchecker desktop binary to access local filesystem & SQLite analysis.
          </div>
        )}

        <main className="min-h-0 flex-1 overflow-hidden">
          {section === 'checker' && (
            <CheckerView
              subTab={checkerTab}
              onSubTabChange={setCheckerTab}
              categories={categories}
              services={services}
              selectedServiceIds={selectedServiceIds}
              onToggleService={handleToggleService}
              onSelectAllVisible={handleSelectAllVisible}
              onClearSelection={() => setSelectedServiceIds(new Set())}
              onUpdateServiceSettings={handleUpdateServiceSettings}
              sourceFolder={sourceFolder}
              inspection={inspection}
              inspecting={inspecting}
              onBrowseFolder={handleBrowseFolder}
              onClearFolder={() => {
                setSourceFolder('');
                setInspection(null);
              }}
              onRefreshFolder={() => void inspectFolder(sourceFolder)}
              onDropPath={(p) => void inspectFolder(p)}
              isChecking={isChecking}
              progress={progress}
              lastDetail={lastDetail}
              onStartCheck={handleStartCheck}
              onCancelCheck={handleCancelCheck}
              lang={lang}
            />
          )}

          {section === 'sorter' && (
            <SorterView
              sourceFolder={sourceFolder}
              inspection={inspection}
              inspecting={inspecting}
              onBrowseFolder={handleBrowseFolder}
              onClearFolder={() => {
                setSourceFolder('');
                setInspection(null);
              }}
              onRefreshFolder={() => void inspectFolder(sourceFolder)}
              onDropPath={(p) => void inspectFolder(p)}
              onNotify={notify}
              lang={lang}
            />
          )}

          {section === 'sessions' && (
            <SessionsView
              sessions={sessions}
              onRefresh={() => void loadSessions()}
              onRerun={handleRerunSession}
              onNotify={notify}
              lang={lang}
            />
          )}

          {section === 'settings' && (
            <SettingsView
              settings={settings}
              status={status}
              license={license}
              onLicenseChanged={(next) => setLicense(next)}
              onSave={handleSaveSettings}
              onReset={handleResetSettings}
              onNotify={notify}
              lang={lang}
            />
          )}
        </main>
      </div>

      <ToastStack
        toasts={toasts}
        onDismiss={(id) => setToasts((prev) => prev.filter((item) => item.id !== id))}
      />
    </div>
  );
}
