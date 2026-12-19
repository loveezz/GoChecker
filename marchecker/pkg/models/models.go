package models

import "time"

// SessionStatus represents the lifecycle state of a checker session.
type SessionStatus string

const (
	StatusCompleted SessionStatus = "Completed"
	StatusRunning   SessionStatus = "Running"
	StatusFailed    SessionStatus = "Failed"
	StatusCancelled SessionStatus = "Cancelled"
)

// MaskingLevel controls how sensitive cookie values are redacted.
type MaskingLevel string

const (
	MaskingStrict     MaskingLevel = "strict"      // always "••••••••"
	MaskingStandard   MaskingLevel = "standard"    // first 2 + bullets + last 2 (only if len >= 8)
	MaskingLengthOnly MaskingLevel = "length_only" // "[len=32]"
)

// CookieFormat identifies the detected source file format.
type CookieFormat string

const (
	FormatUnknown  CookieFormat = "unknown"
	FormatJSON     CookieFormat = "json"
	FormatNetscape CookieFormat = "netscape"
	FormatTXT      CookieFormat = "txt"
	FormatSQLite   CookieFormat = "sqlite"
)

// Category groups related services in the catalog.
type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	NameRU    string `json:"nameRu"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sortOrder"`
	Count     int    `json:"count"`
}

// Service describes a supported local cookie analysis target.
type Service struct {
	ID              string   `json:"id"`
	CategoryID      string   `json:"categoryId"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	DescriptionRU   string   `json:"descriptionRu"`
	Domains         []string `json:"domains"`
	CookieHints     []string `json:"cookieHints"`
	IconKey         string   `json:"iconKey"`
	AccentColor     string   `json:"accentColor"`
	HasSettings     bool     `json:"hasSettings"`
	CustomDomains   []string `json:"customDomains"`
	RequiredCookies []string `json:"requiredCookies"`
	ExpiryWarnDays  int      `json:"expiryWarnDays"`
	SortOrder       int      `json:"sortOrder"`
}

// ServiceSettingsUpdate updates per-service local analysis preferences.
type ServiceSettingsUpdate struct {
	ServiceID       string   `json:"serviceId"`
	CustomDomains   []string `json:"customDomains"`
	RequiredCookies []string `json:"requiredCookies"`
	ExpiryWarnDays  int      `json:"expiryWarnDays"`
}

// RawCookie is strictly ephemeral and used ONLY inside parser -> analyzer pipelines.
// Never serialize, log, return over IPC, or persist RawCookie.
type RawCookie struct {
	Domain       string
	IncludeSub   bool
	Path         string
	Secure       bool
	HttpOnly     bool
	SameSite     string
	HasExpiry    bool
	ExpiresAt    time.Time
	IsSession    bool
	Name         string
	Value        string
	SourceFile   string
	SourceLine   int
	SourceFormat CookieFormat
	RawParseErr  string
}

// MaskedCookieSample holds non-sensitive metadata for UI display and aggregated reports.
type MaskedCookieSample struct {
	Domain       string       `json:"domain"`
	Name         string       `json:"name"`
	Path         string       `json:"path"`
	MaskedValue  string       `json:"maskedValue"`
	ValueLength  int          `json:"valueLength"`
	Secure       bool         `json:"secure"`
	HttpOnly     bool         `json:"httpOnly"`
	SameSite     string       `json:"sameSite"`
	ExpiresAt    string       `json:"expiresAt,omitempty"`
	IsSession    bool         `json:"isSession"`
	IsExpired    bool         `json:"isExpired"`
	ExpiringSoon bool         `json:"expiringSoon"`
	IsValid      bool         `json:"isValid"`
	IsDuplicate  bool         `json:"isDuplicate"`
	ServiceID    string       `json:"serviceId,omitempty"`
	ServiceName  string       `json:"serviceName,omitempty"`
	CategoryID   string       `json:"categoryId,omitempty"`
	Issues       []string     `json:"issues,omitempty"`
	SourceFile   string       `json:"sourceFile"`
	SourceFormat CookieFormat `json:"sourceFormat"`
}

// FolderInspection reports read access and supported file counts without altering files.
type FolderInspection struct {
	Path            string            `json:"path"`
	Exists          bool              `json:"exists"`
	Readable        bool              `json:"readable"`
	Error           string            `json:"error,omitempty"`
	TotalFiles      int               `json:"totalFiles"`
	SupportedFiles  int               `json:"supportedFiles"`
	SkippedOversize int               `json:"skippedOversize"`
	UnreadableFiles int               `json:"unreadableFiles"`
	TotalBytes      int64             `json:"totalBytes"`
	FormatCounts    map[string]int    `json:"formatCounts"`
	SampleFiles     []InspectedFile   `json:"sampleFiles"`
	Warnings        []string          `json:"warnings,omitempty"`
	InspectedAt     string            `json:"inspectedAt"`
	AllowedByPolicy bool              `json:"allowedByPolicy"`
}

// InspectedFile summarizes a discovered file.
type InspectedFile struct {
	Name      string       `json:"name"`
	RelPath   string       `json:"relPath"`
	SizeBytes int64        `json:"sizeBytes"`
	Format    CookieFormat `json:"format"`
	Readable  bool         `json:"readable"`
	Error     string       `json:"error,omitempty"`
}

// CheckRequest configures a local cookie analysis run.
type CheckRequest struct {
	SourceFolder       string   `json:"sourceFolder"`
	SelectedCategories []string `json:"selectedCategories"`
	SelectedServices   []string `json:"selectedServices"`
}

// FileError records a non-fatal read or parse error.
type FileError struct {
	File    string `json:"file"`
	Message string `json:"message"`
}

// CheckProgress is emitted periodically via Wails events while running.
type CheckProgress struct {
	SessionID      string      `json:"sessionId"`
	Status         string      `json:"status"`
	FilesTotal     int         `json:"filesTotal"`
	FilesProcessed int         `json:"filesProcessed"`
	RecordsFound   int         `json:"recordsFound"`
	ValidCount     int         `json:"validCount"`
	InvalidCount   int         `json:"invalidCount"`
	ExpiredCount   int         `json:"expiredCount"`
	DuplicateCount int         `json:"duplicateCount"`
	ErrorCount     int         `json:"errorCount"`
	CurrentFile    string      `json:"currentFile"`
	Percent        float64     `json:"percent"`
	ElapsedMs      int64       `json:"elapsedMs"`
	RecentErrors   []FileError `json:"recentErrors,omitempty"`
}

// ServiceAggregate holds aggregated non-sensitive results for a single service.
type ServiceAggregate struct {
	ServiceID            string               `json:"serviceId"`
	ServiceName          string               `json:"serviceName"`
	CategoryID           string               `json:"categoryId"`
	MatchedDomains       []string             `json:"matchedDomains"`
	TotalRecords         int                  `json:"totalRecords"`
	ValidRecords         int                  `json:"validRecords"`
	InvalidRecords       int                  `json:"invalidRecords"`
	ExpiredRecords       int                  `json:"expiredRecords"`
	DuplicateRecords     int                  `json:"duplicateRecords"`
	SecureCount          int                  `json:"secureCount"`
	HttpOnlyCount        int                  `json:"httpOnlyCount"`
	SameSiteCount        int                  `json:"sameSiteCount"`
	MissingSecurityCount int                  `json:"missingSecurityCount"`
	ExpiringSoonCount    int                  `json:"expiringSoonCount"`
	Warnings             []string             `json:"warnings"`
	MaskedSamples        []MaskedCookieSample `json:"maskedSamples"`
}

// Session summarizes a historical analysis run.
type Session struct {
	ID                 string        `json:"id"`
	StartedAt          string        `json:"startedAt"`
	FinishedAt         string        `json:"finishedAt,omitempty"`
	SourceFolder       string        `json:"sourceFolder"`
	SelectedCategories []string      `json:"selectedCategories"`
	SelectedServices   []string      `json:"selectedServices"`
	FilesTotal         int           `json:"filesTotal"`
	FilesProcessed     int           `json:"filesProcessed"`
	RecordsFound       int           `json:"recordsFound"`
	ValidCount         int           `json:"validCount"`
	InvalidCount       int           `json:"invalidCount"`
	ExpiredCount       int           `json:"expiredCount"`
	DuplicateCount     int           `json:"duplicateCount"`
	ErrorCount         int           `json:"errorCount"`
	DurationMs         int64         `json:"durationMs"`
	Status             SessionStatus `json:"status"`
	ResultsFolder      string        `json:"resultsFolder"`
	Errors             []FileError   `json:"errors"`
}

// SessionDetail bundles a session header with its aggregated service results.
type SessionDetail struct {
	Session Session            `json:"session"`
	Results []ServiceAggregate `json:"results"`
}

// AppearanceSettings configures look & feel.
type AppearanceSettings struct {
	Theme            string `json:"theme"`            // "light" | "dark" | "system"
	WindowOpacity    int    `json:"windowOpacity"`    // 75..100
	ReducedMotion    bool   `json:"reducedMotion"`
	SidebarCollapsed bool   `json:"sidebarCollapsed"`
}

// PerformanceSettings configures resource usage and concurrency.
type PerformanceSettings struct {
	WorkerCount       int  `json:"workerCount"`       // 1..32
	MaxFileSizeMB     int  `json:"maxFileSizeMB"`     // 1..500
	MaxRecordsPerFile int  `json:"maxRecordsPerFile"` // 1000..1000000
	BufferSizeKB      int  `json:"bufferSizeKB"`      // 16..1024
	AutoSaveResults   bool `json:"autoSaveResults"`
	MemoryLimitMB     int  `json:"memoryLimitMB"` // 128..4096
}

// SecuritySettings configures privacy and storage policies.
type SecuritySettings struct {
	MaskingLevel           MaskingLevel `json:"maskingLevel"`
	HistoryRetentionDays   int          `json:"historyRetentionDays"` // 0 = keep forever, 1..3650
	CleanTempOnExit        bool         `json:"cleanTempOnExit"`
	AllowedSourceRoots     []string     `json:"allowedSourceRoots"`
	RestrictToAllowedRoots bool         `json:"restrictToAllowedRoots"`
}

// GeneralSettings configures app behavior.
type GeneralSettings struct {
	Language         string `json:"language"` // "en" | "ru"
	AutoCheckUpdates bool   `json:"autoCheckUpdates"`
	LaunchAtStartup  bool   `json:"launchAtStartup"`
	ResultsBaseDir   string `json:"resultsBaseDir"`
	Version          string `json:"version"`
}

// AppSettings combines all settings groups.
type AppSettings struct {
	Appearance  AppearanceSettings  `json:"appearance"`
	Performance PerformanceSettings `json:"performance"`
	Security    SecuritySettings    `json:"security"`
	General     GeneralSettings     `json:"general"`
}

// MatchMode defines how sorter rules compare domains and cookie names.
type MatchMode string

const (
	MatchContains MatchMode = "contains"
	MatchEquals   MatchMode = "equals"
	MatchSuffix   MatchMode = "suffix"
)

// SorterRuleCondition matches a cookie record by domain and/or cookie name.
type SorterRuleCondition struct {
	Domain     string    `json:"domain"`
	DomainMode MatchMode `json:"domainMode"`
	CookieName string    `json:"cookieName"`
	NameMode   MatchMode `json:"nameMode"`
}

// SorterRuleGroup mirrors the reference "Cookie Group" card.
type SorterRuleGroup struct {
	ID             string                `json:"id"`
	Name           string                `json:"name"`
	Enabled        bool                  `json:"enabled"`
	Rules          []SorterRuleCondition `json:"rules"`
	ValidOnly      bool                  `json:"validOnly"`
	UnexpiredOnly  bool                  `json:"unexpiredOnly"`
	ExportNetscape bool                  `json:"exportNetscape"`
	ExportJSON     bool                  `json:"exportJSON"`
	OutputPath     string                `json:"outputPath"`
	SortOrder      int                   `json:"sortOrder"`
}

// SorterMode chooses how files/records are organized.
type SorterMode string

const (
	SorterModeRules      SorterMode = "rules"
	SorterModeCategory   SorterMode = "category"
	SorterModeDomain     SorterMode = "domain"
	SorterModeDuplicates SorterMode = "duplicates"
)

// SorterAction selects how files are applied on confirmation.
type SorterAction string

const (
	SorterActionCopy SorterAction = "copy"
	SorterActionMove SorterAction = "move"
)

// SorterPreviewRequest builds a dry-run plan before touching files.
type SorterPreviewRequest struct {
	SourceFolder string            `json:"sourceFolder"`
	OutputRoot   string            `json:"outputRoot"`
	Mode         SorterMode        `json:"mode"`
	Action       SorterAction      `json:"action"`
	RuleGroups   []SorterRuleGroup `json:"ruleGroups"`
}

// PlannedFileOp describes one proposed file operation in the sorter preview.
type PlannedFileOp struct {
	ID             string       `json:"id"`
	SourceFile     string       `json:"sourceFile"`
	SourceRel      string       `json:"sourceRel"`
	TargetFile     string       `json:"targetFile"`
	TargetRel      string       `json:"targetRel"`
	Action         SorterAction `json:"action"`
	Format         CookieFormat `json:"format"`
	Bucket         string       `json:"bucket"`
	MatchedRecords int          `json:"matchedRecords"`
	IsDuplicate    bool         `json:"isDuplicate"`
	DuplicateOf    string       `json:"duplicateOf,omitempty"`
	Reason         string       `json:"reason"`
	SizeBytes      int64        `json:"sizeBytes"`
}

// SorterPlan is a confirmed-required dry-run plan.
type SorterPlan struct {
	ID              string          `json:"id"`
	SourceFolder    string          `json:"sourceFolder"`
	OutputRoot      string          `json:"outputRoot"`
	Mode            SorterMode      `json:"mode"`
	Action          SorterAction    `json:"action"`
	CreatedAt       string          `json:"createdAt"`
	TotalFiles      int             `json:"totalFiles"`
	MatchedFiles    int             `json:"matchedFiles"`
	DuplicateFiles  int             `json:"duplicateFiles"`
	FormatCounts    map[string]int  `json:"formatCounts"`
	BucketCounts    map[string]int  `json:"bucketCounts"`
	Operations      []PlannedFileOp `json:"operations"`
	Warnings        []string        `json:"warnings"`
	Errors          []FileError     `json:"errors"`
}

// SorterApplyResult summarizes an executed sorter plan.
type SorterApplyResult struct {
	PlanID        string      `json:"planId"`
	Action        SorterAction `json:"action"`
	OutputRoot    string      `json:"outputRoot"`
	Succeeded     int         `json:"succeeded"`
	Skipped       int         `json:"skipped"`
	Failed        int         `json:"failed"`
	ExportedFiles []string    `json:"exportedFiles"`
	Errors        []FileError `json:"errors"`
	CompletedAt   string      `json:"completedAt"`
}

// SystemStatus reports local backend health for the top bar indicator.
type SystemStatus struct {
	Online       bool   `json:"online"`
	Mode         string `json:"mode"`
	DatabasePath string `json:"databasePath"`
	ResultsDir   string `json:"resultsDir"`
	Version      string `json:"version"`
	ServiceCount int    `json:"serviceCount"`
	IsChecking   bool   `json:"isChecking"`
	OS           string `json:"os"`
}
