package webapi

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"tns65/internal/bank"
	"tns65/internal/db"
	"tns65/internal/enginepath"
	"tns65/internal/journal"
	"tns65/internal/langpack"
	"tns65/internal/models"
	"tns65/internal/structural"
	"tns65/internal/supervisor"
	"tns65/internal/swarm"
	"tns65/internal/textlimit"
	"tns65/internal/turn"
	"tns65/internal/workshop"
)

// Service — зависимости и состояние webapi, явные вместо пакетных глобусов
// (D-065). Один экземпляр на сервер: второй сервер в процессе не перетирает
// состояние первого, а тесты подменяют поля вместо глобальных переменных.
type Service struct {
	// Hub и журнал станка — общие для экранов и каналов.
	Hub *Hub
	Log *journal.Logger

	// Конвейер хода и рождения мира.
	Clock      turn.ClockSource
	Weaver     turn.ProseSlot
	Lemmatizer turn.Lemmatizer
	Embedder   models.Embedder
	AtlasEmbed models.Embedder
	DriftDraw  func() float64

	// Пути и фабрики подмены.
	WorldsRoot         string
	BaseRoot           string
	BookRoot           string
	LibraryRoot        string
	MCPRoot            string
	AtlasRoot          string
	AtlasBaseDB        string
	WorldDB            func(slug string) string
	LitDB              func(slug string) string
	ModelsRoot         string
	SettingsConfigPath string
	SettingsTOMLPath   string
	ProvidersTOMLPath  string
	CoeffsConfigPath   string
	LemmatizerPackDir  string
	ProviderUsagePath  string
	MonitorJournalPath string
	FirstRunStatePath  string
	ActiveStatePath    string
	ModelDownloadDirs  func() []string

	LlamaConfigPath     string
	LlamaInstallScript  string
	LlamaBinDir         string
	LlamaVersionTimeout time.Duration
	LlamaInstallTimeout time.Duration
	LlamaScanTimeout    time.Duration
	LlamaScanRoot       string
	LlamaCandidateDirs  []string
	LlamaLookPath       func(string) (string, error)
	LlamaDownloadHosts  []string

	Limits textlimit.Limits
	Static *staticWeb

	// Хуки рантайма: ставит main после сборки сервера.
	SupervisorStatus func() []supervisor.ChildStatus
	ModelChildSwitch func(supervisor.Config) error
	ModelChildStop   func(name string) error
	TelegramRestart  func(context.Context) error
	StopTelegram     func()
	NewBot           func(TunnelConfig, *journal.Logger) *TelegramBot
	TelegramBaseURL  string

	// Фабрики и точки подмены.
	ForgeLaunch      forgeLaunchFunc
	ForgeBookRun     func(world, lit *db.Handle, inputPath string, progress func(done, total int)) error
	FetchModelToFile modelDownloadFunc
	ListGeminiModels func(context.Context, string, string) ([]geminiModelInfo, error)
	ListOpenAIModels func(context.Context, string, string, time.Duration) ([]string, error)
	OpenWorldForge   func(slug string) (*db.Handle, error)

	// Состояние процесса.
	activeMu   sync.Mutex
	activeSlug string

	lastActiveMu sync.Mutex
	lastActive   map[string]time.Time

	schedMu sync.Mutex
	sched   WorkshopScheduler

	botRunning    atomic.Bool
	botGeneration atomic.Int64

	channelRestartMu      sync.Mutex
	channelRestartWarning string

	modelJobsMu sync.Mutex
	modelJobs   map[string]modelJobState

	llamaInstallMu  sync.Mutex
	llamaInstallNow llamaInstallStatus

	activeForge   forgeRun
	genServedRole atomic.Pointer[string]
	streamSeq     atomic.Uint64

	// Состояние банка на мир: кэш узоров с пределом, окно повторяемости и кэш
	// тегов пула (D-112, D-114, D-115) — вместо пакетного глобала.
	bankMu     sync.Mutex
	bankStates map[string]*bank.State
}

// Deps — внешние зависимости сервера. Нулевые значения получают дефолты
// прежних глобусов; main заполняет конвейер и хуки, тесты — пути и фабрики.
type Deps struct {
	Hub *Hub
	Log *journal.Logger

	Clock      turn.ClockSource
	Weaver     turn.ProseSlot
	Lemmatizer turn.Lemmatizer
	Embedder   models.Embedder
	AtlasEmbed models.Embedder
	DriftDraw  func() float64
	Sched      WorkshopScheduler

	WorldsRoot         string
	BaseRoot           string
	BookRoot           string
	LibraryRoot        string
	MCPRoot            string
	AtlasRoot          string
	AtlasBaseDB        string
	WorldDB            func(slug string) string
	LitDB              func(slug string) string
	ModelsRoot         string
	SettingsConfigPath string
	SettingsTOMLPath   string
	ProvidersTOMLPath  string
	CoeffsConfigPath   string
	LemmatizerPackDir  string
	ProviderUsagePath  string
	MonitorJournalPath string
	FirstRunStatePath  string
	ActiveStatePath    string
	ModelDownloadDirs  func() []string

	LlamaConfigPath     string
	LlamaInstallScript  string
	LlamaBinDir         string
	LlamaVersionTimeout time.Duration
	LlamaInstallTimeout time.Duration
	LlamaScanTimeout    time.Duration
	LlamaScanRoot       string
	LlamaCandidateDirs  []string
	LlamaLookPath       func(string) (string, error)
	LlamaDownloadHosts  []string

	Limits *textlimit.Limits
	Static *staticWeb

	SupervisorStatus func() []supervisor.ChildStatus
	ModelChildSwitch func(supervisor.Config) error
	ModelChildStop   func(name string) error
	TelegramRestart  func(context.Context) error
	StopTelegram     func()
	NewBot           func(TunnelConfig, *journal.Logger) *TelegramBot
	TelegramBaseURL  string

	ForgeLaunch      forgeLaunchFunc
	ForgeBookRun     func(world, lit *db.Handle, inputPath string, progress func(done, total int)) error
	FetchModelToFile modelDownloadFunc
	ListGeminiModels func(context.Context, string, string) ([]geminiModelInfo, error)
	ListOpenAIModels func(context.Context, string, string, time.Duration) ([]string, error)
	OpenWorldForge   func(slug string) (*db.Handle, error)
}

// NewService собирает сервис из зависимостей: пустые поля получают значения
// прежних пакетных глобусов, затем восстанавливается активный мир.
func NewService(d Deps) *Service {
	s := &Service{
		Hub:                 d.Hub,
		Log:                 d.Log,
		Clock:               d.Clock,
		Weaver:              d.Weaver,
		Lemmatizer:          d.Lemmatizer,
		Embedder:            d.Embedder,
		AtlasEmbed:          d.AtlasEmbed,
		DriftDraw:           d.DriftDraw,
		WorldsRoot:          d.WorldsRoot,
		BaseRoot:            d.BaseRoot,
		BookRoot:            d.BookRoot,
		LibraryRoot:         d.LibraryRoot,
		MCPRoot:             d.MCPRoot,
		AtlasRoot:           d.AtlasRoot,
		AtlasBaseDB:         d.AtlasBaseDB,
		WorldDB:             d.WorldDB,
		LitDB:               d.LitDB,
		ModelsRoot:          d.ModelsRoot,
		SettingsConfigPath:  d.SettingsConfigPath,
		SettingsTOMLPath:    d.SettingsTOMLPath,
		ProvidersTOMLPath:   d.ProvidersTOMLPath,
		CoeffsConfigPath:    d.CoeffsConfigPath,
		LemmatizerPackDir:   d.LemmatizerPackDir,
		ProviderUsagePath:   d.ProviderUsagePath,
		MonitorJournalPath:  d.MonitorJournalPath,
		FirstRunStatePath:   d.FirstRunStatePath,
		ActiveStatePath:     d.ActiveStatePath,
		ModelDownloadDirs:   d.ModelDownloadDirs,
		LlamaConfigPath:     d.LlamaConfigPath,
		LlamaInstallScript:  d.LlamaInstallScript,
		LlamaBinDir:         d.LlamaBinDir,
		LlamaVersionTimeout: d.LlamaVersionTimeout,
		LlamaInstallTimeout: d.LlamaInstallTimeout,
		LlamaScanTimeout:    d.LlamaScanTimeout,
		LlamaScanRoot:       d.LlamaScanRoot,
		LlamaCandidateDirs:  d.LlamaCandidateDirs,
		LlamaLookPath:       d.LlamaLookPath,
		LlamaDownloadHosts:  d.LlamaDownloadHosts,
		Static:              d.Static,
		SupervisorStatus:    d.SupervisorStatus,
		ModelChildSwitch:    d.ModelChildSwitch,
		ModelChildStop:      d.ModelChildStop,
		TelegramRestart:     d.TelegramRestart,
		StopTelegram:        d.StopTelegram,
		NewBot:              d.NewBot,
		TelegramBaseURL:     d.TelegramBaseURL,
		ForgeLaunch:         d.ForgeLaunch,
		ForgeBookRun:        d.ForgeBookRun,
		FetchModelToFile:    d.FetchModelToFile,
		ListGeminiModels:    d.ListGeminiModels,
		ListOpenAIModels:    d.ListOpenAIModels,
		OpenWorldForge:      d.OpenWorldForge,
		lastActive:          map[string]time.Time{},
		modelJobs:           map[string]modelJobState{},
	}
	if d.Limits != nil {
		s.Limits = *d.Limits
	}
	s.sched = d.Sched
	s.applyDefaults()
	// Активный мир переживает перезапуск: выбор восстанавливается при сборке
	// сервиса, а не при сборке маршрутов — роутер диск не трогает.
	s.restoreActiveWorld()
	return s
}

// httpHandler разрешает статику и лимиты под конфигурацию и заворачивает
// роутер в журнал доступа.
func (sv *Service) httpHandler(cfg Config) http.Handler {
	cfg = cfg.withDefaults()
	if cfg.Logger != nil {
		sv.Log = cfg.Logger
	}
	sv.Static = resolveStatic(cfg.WebDir, cfg.Logger)
	sv.Limits = loadInputLimits(sv.SettingsConfigPath)
	sv.bindMonitorJournal(sv.Log)
	return accessLog(sv.newRouter(), sv.Log)
}

// applyDefaults заполняет незаданные зависимости прежними значениями глобусов.
func (sv *Service) applyDefaults() {
	if sv.Hub == nil {
		sv.Hub = NewHub()
	}
	if sv.Clock == nil {
		sv.Clock = wallChatClock{}
	}
	if sv.WorldsRoot == "" {
		sv.WorldsRoot = db.WorldsRoot
	}
	if sv.BaseRoot == "" {
		sv.BaseRoot = db.BaseRoot
	}
	if sv.BookRoot == "" {
		sv.BookRoot = db.WorldsRoot
	}
	if sv.LibraryRoot == "" {
		sv.LibraryRoot = db.WorldsRoot
	}
	if sv.MCPRoot == "" {
		sv.MCPRoot = db.WorldsRoot
	}
	if sv.AtlasRoot == "" {
		sv.AtlasRoot = db.WorldsRoot
	}
	if sv.ModelsRoot == "" {
		sv.ModelsRoot = filepath.Join(sv.WorldsRoot, "models")
	}
	if sv.SettingsConfigPath == "" {
		sv.SettingsConfigPath = "config.yaml"
	}
	if sv.SettingsTOMLPath == "" {
		sv.SettingsTOMLPath = "settings.toml"
	}
	if sv.ProvidersTOMLPath == "" {
		sv.ProvidersTOMLPath = "providers.toml"
	}
	if sv.CoeffsConfigPath == "" {
		sv.CoeffsConfigPath = "config.yaml"
	}
	if sv.LemmatizerPackDir == "" {
		root, _ := enginepath.Root()
		sv.LemmatizerPackDir = langpack.Dir(root, "")
	}
	if sv.ProviderUsagePath == "" {
		sv.ProviderUsagePath = filepath.Join("state", "usage.jsonl")
	}
	if sv.MonitorJournalPath == "" {
		sv.MonitorJournalPath = "state/journal/engine.log"
	}
	if sv.FirstRunStatePath == "" {
		sv.FirstRunStatePath = "state/first-run.json"
	}
	if sv.ActiveStatePath == "" {
		sv.ActiveStatePath = filepath.Join("state", "active_world")
	}
	if sv.WorldDB == nil {
		sv.WorldDB = func(slug string) string {
			return filepath.Join(sv.WorldsRoot, "worlds", slug, slug+".db")
		}
	}
	if sv.LitDB == nil {
		sv.LitDB = func(_ string) string {
			return filepath.Join(sv.WorldsRoot, "literary.db")
		}
	}
	if sv.ModelDownloadDirs == nil {
		sv.ModelDownloadDirs = func() []string {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil
			}
			return []string{filepath.Join(home, "Загрузки"), filepath.Join(home, "Downloads")}
		}
	}
	if sv.LlamaConfigPath == "" {
		sv.LlamaConfigPath = sv.SettingsConfigPath
	}
	if sv.LlamaInstallScript == "" {
		sv.LlamaInstallScript = filepath.Join("scripts", "install-llama.sh")
	}
	if sv.LlamaBinDir == "" {
		sv.LlamaBinDir = "bin"
	}
	if sv.LlamaVersionTimeout == 0 {
		sv.LlamaVersionTimeout = 5 * time.Second
	}
	if sv.LlamaInstallTimeout == 0 {
		sv.LlamaInstallTimeout = 15 * time.Minute
	}
	if sv.LlamaScanTimeout == 0 {
		sv.LlamaScanTimeout = 15 * time.Second
	}
	if sv.LlamaScanRoot == "" {
		sv.LlamaScanRoot = defaultLlamaScanRoot()
	}
	if sv.LlamaCandidateDirs == nil {
		sv.LlamaCandidateDirs = defaultLlamaCandidateDirs()
	}
	if sv.LlamaLookPath == nil {
		sv.LlamaLookPath = exec.LookPath
	}
	if sv.LlamaDownloadHosts == nil {
		sv.LlamaDownloadHosts = []string{"github.com", "objects.githubusercontent.com"}
	}
	if sv.Limits.PlayerMessage == 0 && sv.Limits.WorldDescription == 0 {
		sv.Limits = textlimit.DefaultLimits()
	}
	if sv.Static == nil {
		sv.Static = embedStatic()
	}
	if sv.ForgeLaunch == nil {
		sv.ForgeLaunch = swarm.LaunchContext
	}
	if sv.ForgeBookRun == nil {
		sv.ForgeBookRun = func(world, lit *db.Handle, inputPath string, progress func(done, total int)) error {
			// D-172: порча реестра семей не выключает композицию молча — ошибка
			// видна в журнале станка, а ковка не стартует.
			fams, err := structural.LoadFamilies(filepath.Join(sv.BaseRoot, "archetypes.json"))
			if err != nil {
				if sv.Log != nil {
					_ = sv.Log.Event("forge", journal.EventForgeLaunchFailed,
						journal.Field{Key: "reason", Value: err.Error()})
				}
				return fmt.Errorf("ковка: реестр семей: %w", err)
			}
			_, err = workshop.RunForgeBook(context.Background(), world, lit, inputPath, workshop.ForgeBookOptions{
				Families: fams,
				Progress: progress,
			})
			return err
		}
	}
	if sv.FetchModelToFile == nil {
		sv.FetchModelToFile = models.DownloadFile
	}
	if sv.ListGeminiModels == nil {
		sv.ListGeminiModels = fetchGeminiModels
	}
	if sv.ListOpenAIModels == nil {
		sv.ListOpenAIModels = models.ListOpenAIModels
	}
	if sv.OpenWorldForge == nil {
		sv.OpenWorldForge = func(slug string) (*db.Handle, error) {
			return db.OpenWriterAs(sv.WorldDB(slug), db.DBWorld, db.WriterForge, nil)
		}
	}
	if sv.NewBot == nil {
		sv.NewBot = func(cfg TunnelConfig, logger *journal.Logger) *TelegramBot {
			return NewTelegramBotAt(cfg, logger, sv.TelegramBaseURL)
		}
	}
	if sv.TelegramBaseURL == "" {
		sv.TelegramBaseURL = "https://" + telegramAPIHost
	}
}
