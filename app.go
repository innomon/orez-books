package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"orez-books/pkg/config"
	"orez-books/pkg/database"
	"orez-books/pkg/replication"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx        context.Context
	dbManager  *database.Manager
	config     *config.Config
	replMu     sync.Mutex
	replSvc    *replication.Service
	syncCancel context.CancelFunc
}

// NewApp creates a new App application struct
func NewApp() *App {
	cfg, _ := config.NewConfig("OrezBooks")
	return &App{
		dbManager: database.NewManager(),
		config:    cfg,
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// shutdown is called when the app is closing.
func (a *App) shutdown(ctx context.Context) {
	_ = a.StopReplication()
	_ = a.dbManager.Close()
}

// CheckDbAccess checks if a file is readable and writable
func (a *App) CheckDbAccess(filePath string) bool {
	file, err := os.OpenFile(filePath, os.O_RDWR, 0666)
	if err != nil {
		if os.IsPermission(err) {
			return false
		}
		return false
	}
	file.Close()
	return true
}

// GetDbDefaultPath returns the default path for a new database
func (a *App) GetDbDefaultPath(companyName string) string {
	// In Wails, we don't have app.getPath('documents') directly like Electron.
	// We can use os.UserConfigDir or os.UserHomeDir.
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "." // Fallback to current directory
	}

	// Follow Frappe Books logic: use Documents or UserData. We'll use Documents if available.
	docsDir := filepath.Join(homeDir, "Documents")
	if _, err := os.Stat(docsDir); os.IsNotExist(err) {
		configDir, err := os.UserConfigDir()
		if err == nil {
			docsDir = configDir
		} else {
			docsDir = homeDir
		}
	}

	dbsPath := filepath.Join(docsDir, "Frappe Books")
	backupPath := filepath.Join(dbsPath, "backups")

	_ = os.MkdirAll(backupPath, 0755)

	dbFilePath := filepath.Join(dbsPath, fmt.Sprintf("%s.books.db", companyName))

	if _, err := os.Stat(dbFilePath); err == nil {
		// File exists, ask user via dialog
		res, err := wailsRuntime.MessageDialog(a.ctx, wailsRuntime.MessageDialogOptions{
			Type:    wailsRuntime.QuestionDialog,
			Title:   "File Exists",
			Message: "Filename already exists. Do you want to overwrite the existing file or create a new one?",
			Buttons: []string{"Overwrite", "New"},
		})

		if err == nil && res == "New" {
			timestamp := "new" // In a real scenario, format current time
			dbFilePath = filepath.Join(dbsPath, fmt.Sprintf("%s_%s.books.db", companyName, timestamp))

			wailsRuntime.MessageDialog(a.ctx, wailsRuntime.MessageDialogOptions{
				Type:    wailsRuntime.InfoDialog,
				Title:   "New File",
				Message: fmt.Sprintf("New file: %s", filepath.Base(dbFilePath)),
			})
		}
	}

	return dbFilePath
}

// GetOpenFilePath opens a file selection dialog
func (a *App) GetOpenFilePath(title string) string {
	path, _ := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: title,
	})
	return path
}

// GetSaveFilePath opens a file save dialog
func (a *App) GetSaveFilePath(title string, defaultFilename string) string {
	path, _ := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           title,
		DefaultFilename: defaultFilename,
	})
	return path
}

// ShowError displays an error dialog
func (a *App) ShowError(title string, content string) {
	wailsRuntime.MessageDialog(a.ctx, wailsRuntime.MessageDialogOptions{
		Type:    wailsRuntime.ErrorDialog,
		Title:   title,
		Message: content,
	})
}

// SaveData saves string data to a file
func (a *App) SaveData(data string, savePath string) error {
	return os.WriteFile(savePath, []byte(data), 0644)
}

// DeleteFile deletes a file
func (a *App) DeleteFile(filePath string) error {
	return os.Remove(filePath)
}

// GetEnv returns environment information
func (a *App) GetEnv() map[string]interface{} {
	return map[string]interface{}{
		"isDevelopment": true, // We should detect this based on build tags
		"platform":      runtime.GOOS,
		"version":       "0.36.0",
	}
}

// OpenExternal opens a link in the default browser
func (a *App) OpenExternal(link string) {
	wailsRuntime.BrowserOpenURL(a.ctx, link)
}

// MinimizeMainWindow minimizes the window
func (a *App) MinimizeMainWindow() {
	wailsRuntime.WindowMinimise(a.ctx)
}

// MaximizeMainWindow maximizes or unmaximizes the window
func (a *App) MaximizeMainWindow() {
	// Wails currently has WindowToggleMaximise
	wailsRuntime.WindowToggleMaximise(a.ctx)
}

// CloseMainWindow closes the application
func (a *App) CloseMainWindow() {
	wailsRuntime.Quit(a.ctx)
}

// DbCreate creates a new database
func (a *App) DbCreate(dbPath string, countryCode string) error {
	// CountryCode logic will be handled later, for now just create the DB
	err := a.dbManager.CreateNewDatabase(dbPath)
	if err != nil {
		return err
	}
	if err := a.dbManager.MigrateFromSchemas(countryCode); err != nil {
		return err
	}
	if a.config != nil && a.config.GetReplicationConfig().Enabled {
		_ = a.StartReplication()
	}
	return nil
}

// DbConnect connects to an existing database
func (a *App) DbConnect(dbPath string) error {
	err := a.dbManager.Connect(dbPath)
	if err != nil {
		return err
	}
	// We might want to pass countryCode here too if we store it in config
	if err := a.dbManager.MigrateFromSchemas("-"); err != nil {
		return err
	}
	if a.config != nil && a.config.GetReplicationConfig().Enabled {
		_ = a.StartReplication()
	}
	return nil
}

// DbClose closes the current database connection
func (a *App) DbClose() error {
	_ = a.StopReplication()
	return a.dbManager.Close()
}

// ConfigGet returns a config value
func (a *App) ConfigGet(key string) interface{} {
	return a.config.Get(key)
}

// ConfigSet sets a config value
func (a *App) ConfigSet(key string, value interface{}) error {
	return a.config.Set(key, value)
}

// ConfigDelete deletes a config value
func (a *App) ConfigDelete(key string) error {
	return a.config.Delete(key)
}

// ConfigGetAll returns all config values
func (a *App) ConfigGetAll() map[string]interface{} {
	return a.config.GetAll()
}

// GetReplicationConfig returns the current P2P replication configuration.
func (a *App) GetReplicationConfig() config.ReplicationConfig {
	if a.config == nil {
		return config.ReplicationConfig{}
	}
	return a.config.GetReplicationConfig()
}

// SaveReplicationConfig persists the P2P replication configuration.
func (a *App) SaveReplicationConfig(rc config.ReplicationConfig) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	return a.config.SaveReplicationConfig(rc)
}

// AddReplicationPeer adds or updates a peer in the replication config and connects if running.
func (a *App) AddReplicationPeer(peer config.PeerConfig) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	if err := a.config.AddPeer(peer); err != nil {
		return err
	}
	a.replMu.Lock()
	svc := a.replSvc
	a.replMu.Unlock()
	if svc != nil {
		_ = svc.ConnectEndpoint(peer.Endpoint)
		a.emitReplicationStatus()
	}
	return nil
}

// RemoveReplicationPeer removes a peer from the replication config.
func (a *App) RemoveReplicationPeer(id string) error {
	if a.config == nil {
		return fmt.Errorf("config not initialized")
	}
	return a.config.RemovePeer(id)
}

// StartReplication starts the sqlite-p2p replication service and background sync loop.
func (a *App) StartReplication() error {
	a.replMu.Lock()
	if a.replSvc != nil {
		a.replMu.Unlock()
		return nil
	}

	rc := a.GetReplicationConfig()
	svc := replication.NewService(a.dbManager, replication.Options{
		Config:        rc,
		PreSyncBackup: true,
	})
	baseCtx := a.ctx
	if baseCtx == nil {
		baseCtx = context.Background()
	}
	if err := svc.Start(baseCtx); err != nil {
		a.replMu.Unlock()
		return err
	}

	syncCtx, cancel := context.WithCancel(baseCtx)
	a.replSvc = svc
	a.syncCancel = cancel
	a.replMu.Unlock()

	interval := time.Duration(rc.CDCIntervalMs) * time.Millisecond
	if interval < 500*time.Millisecond {
		interval = 2 * time.Second
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-syncCtx.Done():
				return
			case <-ticker.C:
				_, _ = svc.SyncNow(syncCtx)
				a.emitReplicationStatus()
			}
		}
	}()

	a.emitReplicationStatus()
	return nil
}

// StopReplication stops the background sync goroutine and closes the replication service.
func (a *App) StopReplication() error {
	a.replMu.Lock()
	cancel := a.syncCancel
	svc := a.replSvc
	a.syncCancel = nil
	a.replSvc = nil
	a.replMu.Unlock()

	if cancel != nil {
		cancel()
	}
	if svc != nil {
		err := svc.Stop()
		a.emitReplicationStatus()
		return err
	}
	return nil
}

// TriggerReplicationSync immediately flushes pending local CDC changes.
func (a *App) TriggerReplicationSync() (int, error) {
	a.replMu.Lock()
	svc := a.replSvc
	a.replMu.Unlock()

	if svc == nil {
		return 0, fmt.Errorf("replication service is not running")
	}
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	n, err := svc.SyncNow(ctx)
	a.emitReplicationStatus()
	return n, err
}

// GetReplicationStatus returns the current replication status snapshot.
func (a *App) GetReplicationStatus() replication.Status {
	a.replMu.Lock()
	svc := a.replSvc
	a.replMu.Unlock()

	if svc == nil {
		rc := a.GetReplicationConfig()
		return replication.Status{
			Running:    false,
			NodeID:     rc.NodeID,
			SwarmTopic: rc.SwarmTopic,
		}
	}
	return svc.Status()
}

// VerifyReplicationIntegrity runs post-sync accounting ledger and foreign-key checks.
func (a *App) VerifyReplicationIntegrity() (replication.IntegrityReport, error) {
	return replication.VerifyAccountingIntegrity(a.dbManager.GetDB())
}

func (a *App) emitReplicationStatus() {
	if a.ctx == nil || a.ctx.Value("frontend") == nil {
		return
	}
	wailsRuntime.EventsEmit(a.ctx, "replication:status", a.GetReplicationStatus())
}
