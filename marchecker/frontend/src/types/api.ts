export type SessionStatus = 'Completed' | 'Running' | 'Failed' | 'Cancelled';
export type MaskingLevel = 'strict' | 'standard' | 'length_only';
export type CookieFormat = 'unknown' | 'json' | 'netscape' | 'txt' | 'sqlite';
export type MatchMode = 'contains' | 'equals' | 'suffix';
export type SorterMode = 'rules' | 'category' | 'domain' | 'duplicates';
export type SorterAction = 'copy' | 'move';
export type NavSection = 'checker' | 'sorter' | 'sessions' | 'settings';

export interface Category {
  id: string;
  name: string;
  nameRu: string;
  icon: string;
  sortOrder: number;
  count: number;
}

export interface Service {
  id: string;
  categoryId: string;
  name: string;
  description: string;
  descriptionRu: string;
  domains: string[];
  cookieHints: string[];
  iconKey: string;
  accentColor: string;
  hasSettings: boolean;
  customDomains: string[];
  requiredCookies: string[];
  expiryWarnDays: number;
  sortOrder: number;
}

export interface ServiceSettingsUpdate {
  serviceId: string;
  customDomains: string[];
  requiredCookies: string[];
  expiryWarnDays: number;
}

export interface InspectedFile {
  name: string;
  relPath: string;
  sizeBytes: number;
  format: CookieFormat;
  readable: boolean;
  error?: string;
}

export interface FolderInspection {
  path: string;
  exists: boolean;
  readable: boolean;
  error?: string;
  totalFiles: number;
  supportedFiles: number;
  skippedOversize: number;
  unreadableFiles: number;
  totalBytes: number;
  formatCounts: Record<string, number>;
  sampleFiles: InspectedFile[];
  warnings?: string[];
  inspectedAt: string;
  allowedByPolicy: boolean;
}

export interface CheckRequest {
  sourceFolder: string;
  selectedCategories: string[];
  selectedServices: string[];
}

export interface FileError {
  file: string;
  message: string;
}

export interface CheckProgress {
  sessionId: string;
  status: string;
  filesTotal: number;
  filesProcessed: number;
  recordsFound: number;
  validCount: number;
  invalidCount: number;
  expiredCount: number;
  duplicateCount: number;
  errorCount: number;
  currentFile: string;
  percent: number;
  elapsedMs: number;
  recentErrors?: FileError[];
}

export interface MaskedCookieSample {
  domain: string;
  name: string;
  path: string;
  maskedValue: string;
  valueLength: number;
  secure: boolean;
  httpOnly: boolean;
  sameSite: string;
  expiresAt?: string;
  isSession: boolean;
  isExpired: boolean;
  expiringSoon: boolean;
  isValid: boolean;
  isDuplicate: boolean;
  serviceId?: string;
  serviceName?: string;
  categoryId?: string;
  issues?: string[];
  sourceFile: string;
  sourceFormat: CookieFormat;
}

export interface ServiceAggregate {
  serviceId: string;
  serviceName: string;
  categoryId: string;
  matchedDomains: string[];
  totalRecords: number;
  validRecords: number;
  invalidRecords: number;
  expiredRecords: number;
  duplicateRecords: number;
  secureCount: number;
  httpOnlyCount: number;
  sameSiteCount: number;
  missingSecurityCount: number;
  expiringSoonCount: number;
  warnings: string[];
  maskedSamples: MaskedCookieSample[];
}

export interface Session {
  id: string;
  startedAt: string;
  finishedAt?: string;
  sourceFolder: string;
  selectedCategories: string[];
  selectedServices: string[];
  filesTotal: number;
  filesProcessed: number;
  recordsFound: number;
  validCount: number;
  invalidCount: number;
  expiredCount: number;
  duplicateCount: number;
  errorCount: number;
  durationMs: number;
  status: SessionStatus;
  resultsFolder: string;
  errors: FileError[];
}

export interface SessionDetail {
  session: Session;
  results: ServiceAggregate[];
}

export interface AppearanceSettings {
  theme: 'light' | 'dark' | 'system';
  windowOpacity: number;
  reducedMotion: boolean;
  sidebarCollapsed: boolean;
}

export interface PerformanceSettings {
  workerCount: number;
  maxFileSizeMB: number;
  maxRecordsPerFile: number;
  bufferSizeKB: number;
  autoSaveResults: boolean;
  memoryLimitMB: number;
}

export interface SecuritySettings {
  maskingLevel: MaskingLevel;
  historyRetentionDays: number;
  cleanTempOnExit: boolean;
  allowedSourceRoots: string[];
  restrictToAllowedRoots: boolean;
}

export interface GeneralSettings {
  language: 'en' | 'ru';
  autoCheckUpdates: boolean;
  launchAtStartup: boolean;
  resultsBaseDir: string;
  version: string;
}

export interface AppSettings {
  appearance: AppearanceSettings;
  performance: PerformanceSettings;
  security: SecuritySettings;
  general: GeneralSettings;
}

export interface SorterRuleCondition {
  domain: string;
  domainMode: MatchMode;
  cookieName: string;
  nameMode: MatchMode;
}

export interface SorterRuleGroup {
  id: string;
  name: string;
  enabled: boolean;
  rules: SorterRuleCondition[];
  validOnly: boolean;
  unexpiredOnly: boolean;
  exportNetscape: boolean;
  exportJSON: boolean;
  outputPath: string;
  sortOrder: number;
}

export interface SorterPreviewRequest {
  sourceFolder: string;
  outputRoot: string;
  mode: SorterMode;
  action: SorterAction;
  ruleGroups: SorterRuleGroup[];
}

export interface PlannedFileOp {
  id: string;
  sourceFile: string;
  sourceRel: string;
  targetFile: string;
  targetRel: string;
  action: SorterAction;
  format: CookieFormat;
  bucket: string;
  matchedRecords: number;
  isDuplicate: boolean;
  duplicateOf?: string;
  reason: string;
  sizeBytes: number;
}

export interface SorterPlan {
  id: string;
  sourceFolder: string;
  outputRoot: string;
  mode: SorterMode;
  action: SorterAction;
  createdAt: string;
  totalFiles: number;
  matchedFiles: number;
  duplicateFiles: number;
  formatCounts: Record<string, number>;
  bucketCounts: Record<string, number>;
  operations: PlannedFileOp[];
  warnings: string[];
  errors: FileError[];
}

export interface SorterApplyResult {
  planId: string;
  action: SorterAction;
  outputRoot: string;
  succeeded: number;
  skipped: number;
  failed: number;
  exportedFiles: string[];
  errors: FileError[];
  completedAt: string;
}

export interface SystemStatus {
  online: boolean;
  mode: string;
  databasePath: string;
  resultsDir: string;
  version: string;
  serviceCount: number;
  isChecking: boolean;
  os: string;
}

export type LicenseType = 'lifetime' | 'monthly' | 'yearly';
export type LicenseStatus =
  | 'active'
  | 'expired'
  | 'revoked'
  | 'blocked'
  | 'invalid'
  | 'pending'
  | 'offline_grace';

export interface LicenseState {
  activated: boolean;
  allowed: boolean;
  status: LicenseStatus;
  message: string;
  licenseId?: string;
  keyPrefix?: string;
  type?: LicenseType;
  deviceId: string;
  maxDevices?: number;
  activeDevices?: number;
  expiresAt?: string;
  remainingText?: string;
  lastServerCheckAt?: string;
  offlineGraceEndsAt?: string;
  serverUrl: string;
  purchaseUrl: string;
  appHash: string;
  integrityOk: boolean;
  integrityNote?: string;
  configured: boolean;
}
