package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/inficonnect/inficonnect/app/sysproxy"
	"github.com/inficonnect/inficonnect/core"
	"github.com/inficonnect/inficonnect/core/rpc"
)

// mainTopBarHeight matches the custom title bars the frontend draws
// (.titlebar-drag and .main-topbar in frontend/src/styles.css).
const mainTopBarHeight = 44

// mainWindowOptions returns the window options of the main window, keeping its
// title-bar geometry in one place. The macOS traffic lights are inset 16px and
// centred in the 44px top bar (their stock 14px buttons plus 2*15px of
// padding make the strip MyGo reports through --mygo-titlebar-height);
// TitleBarHeight sizes the native window buttons on Windows and Linux.
func mainWindowOptions(hidden bool) mygo.WindowOptions {
	return mygo.WindowOptions{
		Title:          "InfiConnect",
		Width:          1020,
		Height:         700,
		MinWidth:       840,
		MinHeight:      580,
		Hidden:         hidden,
		TitleBarStyle:  mygo.TitleBarHidden,
		TitleBarHeight: mainTopBarHeight,
		TrafficLightPosition: &mygo.Point{
			X: 16,
			Y: 15,
		},
		BackgroundColor: "light-dark(#f5f7fb, #0f1117)",
		URL:             "/",
	}
}

// Run launches the InfiConnect desktop GUI application using mygo and the
// Scheme-B subprocess core engine.
func Run() error {
	application := mygo.App
	application.SetName("InfiConnect")
	application.SetLanguages("zh-Hans", "en")

	svc := NewAppService(nil, nil, nil)
	mygo.Bind(svc)

	var (
		store    *Store
		sp       *sysproxy.Manager
		manager  *core.SessionManager
		mainWin  *mygo.Window
		tray     *TrayController
		quitting bool
	)

	showMainWindow := func() {
		if mainWin == nil || mainWin.IsDestroyed() {
			return
		}
		mainWin.Show()
		mainWin.Focus()
	}

	cleanupSync := func() {
		if sp != nil {
			_ = sp.Disable()
		}
		if manager != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = manager.DisconnectAll(ctx)
			cancel()
			_ = manager.Close()
		}
		svc.close()
		if tray != nil {
			tray.Destroy()
		}
	}

	application.WhenReady(func() {
		var err error
		store, err = OpenStore("", nil)
		if err != nil {
			log.Printf("open profile store: %v", err)
			application.Quit()
			return
		}
		sp = sysproxy.NewManager(store.Dir())

		// Use Scheme B (self-spawned `--core` subprocess per connection) so each
		// simultaneous VPN session is 100% isolated, leak-free on disconnect,
		// and protected against upstream crashes.
		manager = core.NewSessionManager(func() core.Engine {
			return rpc.NewSubprocessEngine(rpc.SubprocessOptions{
				WorkerArgs: []string{"--core"},
			})
		})
		svc.initRuntime(manager, store, sp)

		// Ensure SIGINT/SIGTERM also restores system proxy cleanly.
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
		go func() {
			<-sigCh
			quitting = true
			cleanupSync()
			application.Quit()
		}()

		// Crash-recovery check: restore orphaned system proxy from any abnormal prior exit.
		if recovered, rErr := sp.RecoverIfDirty(); rErr != nil {
			svc.appendLog(core.LogEntry{
				Timestamp: time.Now(),
				Level:     core.LogWarn,
				Source:    "sysproxy",
				Message:   fmt.Sprintf("Failed to recover dirty system proxy state: %v", rErr),
			})
		} else if recovered {
			svc.appendLog(core.LogEntry{
				Timestamp: time.Now(),
				Level:     core.LogInfo,
				Source:    "sysproxy",
				Message:   "Recovered and restored system proxy settings left behind by an abnormal exit",
			})
		}

		cfg := store.GetSettings()
		applyTheme(cfg.Theme)
		applyStartupLanguage(cfg.Language)

		application.SetMenu(buildAppMenu(svc, cfg.Language))

		mainWin = mygo.NewWindow(mainWindowOptions(application.WasOpenedAtLogin()))

		mainWin.OnClose(func(e *mygo.CloseEvent) {
			if !quitting && store.GetSettings().CloseToTray {
				e.PreventDefault()
				mainWin.Hide()
			}
		})

		var trayErr error
		tray, trayErr = NewTrayController(svc, showMainWindow, func() {
			quitting = true
			application.Quit()
		})
		if trayErr != nil {
			log.Printf("tray unavailable: %v", trayErr)
		}

		svc.attachUI(mainWin, tray)
	})

	application.OnWindowAllClosed(func() {
		// Keep running in tray unless quitting.
	})

	application.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			showMainWindow()
		}
	})

	application.OnBeforeQuit(func(*mygo.QuitEvent) {
		quitting = true
		cleanupSync()
	})

	return application.Run()
}

func buildAppMenu(svc *AppService, lang string) *mygo.Menu {
	msgs := messagesForLanguage(lang)
	return mygo.NewMenu([]*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		{Label: msgs.MenuFile, Submenu: []*mygo.MenuItem{
			{Label: msgs.MenuImportTOML, Accelerator: "CmdOrCtrl+I", Click: func(_ *mygo.MenuItem, w *mygo.Window) {
				go func() {
					if svc != nil {
						_, _ = svc.ImportTOMLFile(context.Background())
					}
				}()
			}},
			mygo.Separator(),
			{Role: mygo.RoleClose},
		}},
		{Role: mygo.RoleEditMenu},
		{Role: mygo.RoleViewMenu},
		{Role: mygo.RoleWindowMenu},
	})
}
