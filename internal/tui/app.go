package tui

import (
	"context"
	"time"

	"github.com/rivo/tview"

	"mcpc/internal/cache"
	"mcpc/internal/config"
	"mcpc/internal/custom"
	"mcpc/internal/registry"
	"mcpc/internal/template"
)

// App is the main TUI application
type App struct {
	app             *tview.Application
	pages           *tview.Pages
	registryClient  *registry.Client
	cache           *cache.Cache
	templateManager *template.Manager
	customManager   *custom.Manager
	selectedServers map[string]*registry.Server
	serverConfigs   map[string]*config.ServerConfig
	outputPath      string
	servers         []registry.Server
	serverListView  *ServerListView
}

// NewApp creates a new TUI application
func NewApp(outputPath string) (*App, error) {
	c, err := cache.NewCache(1 * time.Hour)
	if err != nil {
		return nil, err
	}

	templateMgr, err := template.NewManager()
	if err != nil {
		return nil, err
	}

	customMgr, err := custom.NewManager()
	if err != nil {
		return nil, err
	}

	return &App{
		app:             tview.NewApplication(),
		pages:           tview.NewPages(),
		registryClient:  registry.NewClient(),
		cache:           c,
		templateManager: templateMgr,
		customManager:   customMgr,
		selectedServers: make(map[string]*registry.Server),
		serverConfigs:   make(map[string]*config.ServerConfig),
		outputPath:      outputPath,
	}, nil
}

// Run starts the TUI application
func (a *App) Run() error {
	// Load servers first
	if err := a.loadServers(); err != nil {
		return err
	}

	// Show server list as first screen
	a.serverListView = NewServerListView(a)
	a.pages.AddPage("server-list", a.serverListView.Layout(), true, true)

	a.app.SetRoot(a.pages, true)
	a.app.EnableMouse(true)

	return a.app.Run()
}

// loadServers loads servers from cache or API
func (a *App) loadServers() error {
	// Try cache first
	servers, hit, err := a.cache.Get()
	if err == nil && hit {
		a.servers = servers
		return nil
	}

	// Fetch from API
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	servers, err = a.registryClient.FetchAll(ctx)
	if err != nil {
		return err
	}

	// Save to cache
	_ = a.cache.Set(servers)

	a.servers = servers
	return nil
}

// GetServers returns the loaded servers
func (a *App) GetServers() []registry.Server {
	return a.servers
}

// SearchServers searches the registry API for servers matching the query
func (a *App) SearchServers(query string) ([]registry.Server, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return a.registryClient.Search(ctx, query)
}

// ShowServerConfig shows the configuration screen for a server
func (a *App) ShowServerConfig(servers []*registry.Server) {
	if len(servers) == 0 {
		return
	}
	configView := NewServerConfigView(a, servers)
	a.pages.AddPage("server-config", configView.Layout(), true, true)
}

// ShowReview shows the review screen
func (a *App) ShowReview() {
	reviewView := NewReviewView(a)
	a.pages.AddPage("review", reviewView.Layout(), true, true)
}

// ShowTemplateSave shows the template save dialog
func (a *App) ShowTemplateSave() {
	saveDialog := NewTemplateSaveDialog(a)
	a.pages.AddPage("template-save", saveDialog.Layout(), true, true)
}

// ShowTemplateLoad shows the template load dialog
func (a *App) ShowTemplateLoad() {
	loadDialog := NewTemplateLoadDialog(a)
	a.pages.AddPage("template-load", loadDialog.Layout(), true, true)
}

// ShowCustomServerAdd shows the add/edit custom server dialog
func (a *App) ShowCustomServerAdd(existing *custom.Server) {
	dialog := NewCustomServerDialog(a, existing)
	a.pages.AddPage("custom-server-add", dialog.Layout(), true, true)
}

// GetCustomManager returns the custom server manager
func (a *App) GetCustomManager() *custom.Manager {
	return a.customManager
}

// RefreshServerList refreshes the main server list
func (a *App) RefreshServerList() {
	if a.serverListView != nil {
		a.serverListView.Refresh()
	}
}

// GoBack removes the current page and goes back
func (a *App) GoBack() {
	name, _ := a.pages.GetFrontPage()
	if name != "server-list" {
		a.pages.RemovePage(name)
	}
}

// Stop stops the application
func (a *App) Stop() {
	a.app.Stop()
}

// GetApp returns the tview application
func (a *App) GetApp() *tview.Application {
	return a.app
}

// GetPages returns the pages container
func (a *App) GetPages() *tview.Pages {
	return a.pages
}

// GetSelectedServers returns the selected servers
func (a *App) GetSelectedServers() map[string]*registry.Server {
	return a.selectedServers
}

// SetSelectedServers sets the selected servers
func (a *App) SetSelectedServers(servers map[string]*registry.Server) {
	a.selectedServers = servers
}

// GetServerConfigs returns the server configurations
func (a *App) GetServerConfigs() map[string]*config.ServerConfig {
	return a.serverConfigs
}

// SetServerConfig sets a server configuration
func (a *App) SetServerConfig(name string, cfg *config.ServerConfig) {
	a.serverConfigs[name] = cfg
}

// ClearServerConfigs clears all server configurations
func (a *App) ClearServerConfigs() {
	a.serverConfigs = make(map[string]*config.ServerConfig)
}

// GetOutputPath returns the output path
func (a *App) GetOutputPath() string {
	return a.outputPath
}

// GetTemplateManager returns the template manager
func (a *App) GetTemplateManager() *template.Manager {
	return a.templateManager
}

// ShowError shows an error modal
func (a *App) ShowError(message string) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.pages.RemovePage("error")
		})
	a.pages.AddPage("error", modal, true, true)
}

// ShowSuccess shows a success modal
func (a *App) ShowSuccess(message string, onDone func()) {
	modal := tview.NewModal().
		SetText(message).
		AddButtons([]string{"OK"}).
		SetDoneFunc(func(buttonIndex int, buttonLabel string) {
			a.pages.RemovePage("success")
			if onDone != nil {
				onDone()
			}
		})
	a.pages.AddPage("success", modal, true, true)
}
