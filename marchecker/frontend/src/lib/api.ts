import type {
  AppSettings,
  Category,
  CheckRequest,
  FolderInspection,
  LicenseState,
  Service,
  ServiceSettingsUpdate,
  Session,
  SessionDetail,
  SorterApplyResult,
  SorterPlan,
  SorterPreviewRequest,
  SorterRuleGroup,
  SystemStatus,
} from '../types/api';

interface WailsAppBindings {
  GetLicenseState(): Promise<LicenseState>;
  ActivateLicense(key: string, serverURL: string): Promise<LicenseState>;
  ValidateLicense(): Promise<LicenseState>;
  DeactivateLicense(): Promise<LicenseState>;
  OpenExternalURL(rawURL: string): Promise<void>;
  GetSystemStatus(): Promise<SystemStatus>;
  GetCategories(): Promise<Category[]>;
  GetServices(categoryID: string): Promise<Service[]>;
  UpdateServiceSettings(u: ServiceSettingsUpdate): Promise<void>;
  BrowseFolder(title: string): Promise<string>;
  InspectFolder(path: string): Promise<FolderInspection>;
  StartCheck(req: CheckRequest): Promise<string>;
  CancelCheck(): Promise<boolean>;
  GetSessions(limit: number): Promise<Session[]>;
  GetSessionDetail(id: string): Promise<SessionDetail>;
  DeleteSession(id: string): Promise<void>;
  ClearSessions(): Promise<void>;
  GetSettings(): Promise<AppSettings>;
  SaveSettings(s: AppSettings): Promise<AppSettings>;
  ResetSettings(): Promise<AppSettings>;
  CleanupTempFiles(): Promise<number>;
  GetSorterRules(): Promise<SorterRuleGroup[]>;
  SaveSorterRules(groups: SorterRuleGroup[]): Promise<void>;
  PreviewSort(req: SorterPreviewRequest): Promise<SorterPlan>;
  ApplySort(plan: SorterPlan): Promise<SorterApplyResult>;
  ExportSortPlan(plan: SorterPlan, format: string): Promise<string>;
  OpenFolder(path: string): Promise<void>;
  WindowMinimize(): Promise<void>;
  WindowToggleMaximize(): Promise<void>;
  WindowClose(): Promise<void>;
}

interface WailsRuntime {
  EventsOn(eventName: string, callback: (...data: unknown[]) => void): () => void;
  EventsOff(eventName: string): void;
}

declare global {
  interface Window {
    go?: {
      app?: {
        App?: WailsAppBindings;
      };
    };
    runtime?: WailsRuntime;
  }
}

export function isWailsRuntime(): boolean {
  return Boolean(window.go?.app?.App);
}

function bridge(): WailsAppBindings {
  const b = window.go?.app?.App;
  if (!b) {
    throw new Error('Desktop backend bridge is unavailable.');
  }
  return b;
}

export const api = {
  getLicenseState: () => bridge().GetLicenseState(),
  activateLicense: (key: string, serverUrl: string) => bridge().ActivateLicense(key, serverUrl),
  validateLicense: () => bridge().ValidateLicense(),
  deactivateLicense: () => bridge().DeactivateLicense(),
  openExternalURL: (url: string) => bridge().OpenExternalURL(url),
  getSystemStatus: () => bridge().GetSystemStatus(),
  getCategories: () => bridge().GetCategories(),
  getServices: (categoryId = 'all') => bridge().GetServices(categoryId),
  updateServiceSettings: (u: ServiceSettingsUpdate) => bridge().UpdateServiceSettings(u),
  browseFolder: (title = 'Select a source folder') => bridge().BrowseFolder(title),
  inspectFolder: (path: string) => bridge().InspectFolder(path),
  startCheck: (req: CheckRequest) => bridge().StartCheck(req),
  cancelCheck: () => bridge().CancelCheck(),
  getSessions: (limit = 200) => bridge().GetSessions(limit),
  getSessionDetail: (id: string) => bridge().GetSessionDetail(id),
  deleteSession: (id: string) => bridge().DeleteSession(id),
  clearSessions: () => bridge().ClearSessions(),
  getSettings: () => bridge().GetSettings(),
  saveSettings: (s: AppSettings) => bridge().SaveSettings(s),
  resetSettings: () => bridge().ResetSettings(),
  cleanupTempFiles: () => bridge().CleanupTempFiles(),
  getSorterRules: () => bridge().GetSorterRules(),
  saveSorterRules: (groups: SorterRuleGroup[]) => bridge().SaveSorterRules(groups),
  previewSort: (req: SorterPreviewRequest) => bridge().PreviewSort(req),
  applySort: (plan: SorterPlan) => bridge().ApplySort(plan),
  exportSortPlan: (plan: SorterPlan, format: 'json' | 'csv') => bridge().ExportSortPlan(plan, format),
  openFolder: (path: string) => bridge().OpenFolder(path),
  windowMinimize: () => window.go?.app?.App?.WindowMinimize(),
  windowToggleMaximize: () => window.go?.app?.App?.WindowToggleMaximize(),
  windowClose: () => window.go?.app?.App?.WindowClose(),
};

export function onEvent<T>(name: string, handler: (payload: T) => void): () => void {
  const rt = window.runtime;
  if (!rt?.EventsOn) {
    return () => {};
  }
  const off = rt.EventsOn(name, (data: unknown) => {
    handler(data as T);
  });
  return () => {
    if (typeof off === 'function') {
      off();
    }
  };
}
