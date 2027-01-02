//go:build (windows || linux) && !nosystray

package server

import (
	"embed"
	"fmt"
	"fyne.io/systray"
	"github.com/cli/browser"
	"github.com/rs/zerolog/log"
	"os"
	"runtime"
	"seanime/internal/constants"
	"seanime/internal/core"
	"seanime/internal/handlers"
	"seanime/internal/icon"
	"seanime/internal/updater"
)

// runSystray runs the system tray. It blocks until systray.Quit() is called.
// The app loop is started from within onReady so it runs alongside the tray.
func runSystray(webFS *embed.FS, app *core.App, flags core.SeanimeFlags, selfupdater *updater.SelfUpdater) {
	runTray(app, func() { startAppLoop(webFS, app, flags, selfupdater) })
}

// runTray shows the tray while appLoop runs.
func runTray(app *core.App, appLoop func()) {
	// Linux registers the icon while onReady is still running, so what it registers is set
	// before. The title is also the Id under which Plasma remembers whether to show the icon:
	// it must not change between releases. Windows has no title.
	systray.SetTitle("Seanime")
	if runtime.GOOS == "linux" {
		// On Windows a left click opens the menu.
		systray.SetOnTapped(func() { openWebInterface(app) })
	}

	// Blocks until systray.Quit() is called
	systray.Run(onReady(app, appLoop), func() { onExit(app) })
}

// onExit writes the end of the log to the file, which is otherwise only written every few seconds.
func onExit(app *core.App) {
	log.Trace().Msg("systray: Quit system tray")
	if app.OnFlushLogs != nil {
		app.OnFlushLogs()
	}
	if runtime.GOOS == "linux" {
		// The library would now close its D-Bus connection, and panics if there is none.
		os.Exit(0)
	}
}

// openWebInterface does not wait for the browser: the desktop waits for the answer to a click,
// and some openers only return when the browser is closed.
func openWebInterface(app *core.App) {
	go func() {
		if err := browser.OpenURL(app.Config.GetServerURI("127.0.0.1")); err != nil {
			log.Warn().Err(err).Msg("systray: Could not open the web interface")
		}
	}()
}

func addQuitItem() {
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit Seanime", "Quit the whole app")
	mQuit.Enable()
	go func() {
		<-mQuit.ClickedCh
		log.Trace().Msg("systray: Quitting system tray")
		systray.Quit()
	}()
}

func onReady(app *core.App, appLoop func()) func() {
	return func() {
		buildTime := constants.BuildTime
		if buildTime == "" {
			buildTime = "unknown"
		}

		systray.SetTemplateIcon(icon.Data, icon.Data)
		systray.SetTooltip(fmt.Sprintf("Seanime v%s | Build %s", constants.Version, buildTime))
		log.Trace().Msg("systray: App is ready")

		// Menu items
		mVersionInfo := systray.AddMenuItem("Seanime v"+constants.Version, "Seanime version")
		mVersionInfo.Disable()
		mBuildInfo := systray.AddMenuItem("Build: "+buildTime, "Build time")
		mBuildInfo.Disable()
		mWeb := systray.AddMenuItem("Open Seanime", "Open web interface")
		mOpenLibrary := systray.AddMenuItem("Open Anime Library", "Open anime library")
		mOpenDataDir := systray.AddMenuItem("Open Data Directory", "Open data directory")
		mOpenLogsDir := systray.AddMenuItem("Open Log Directory", "Open log directory")

		addQuitItem()

		go func() {
			// Close the systray when the app exits
			defer systray.Quit()

			appLoop()
		}()

		go func() {
			for {
				select {
				case <-mWeb.ClickedCh:
					openWebInterface(app)
				case <-mOpenLibrary.ClickedCh:
					handlers.OpenDirInExplorer(app.LibraryDir)
				case <-mOpenDataDir.ClickedCh:
					handlers.OpenDirInExplorer(app.Config.Data.AppDataDir)
				case <-mOpenLogsDir.ClickedCh:
					handlers.OpenDirInExplorer(app.Config.Logs.Dir)
				}
			}
		}()
	}
}
