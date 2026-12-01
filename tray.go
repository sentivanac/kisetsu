package main

import (
	"bytes"
	"context"
	_ "embed"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"fyne.io/systray"

	"github.com/sentivanac/kisetsu/internal/i18n"
	"github.com/sentivanac/kisetsu/internal/rotation"
)

// trayIcon is the application icon in color, like in the menu (ADR 0042).
//
//go:embed build/linux/icons/64.png
var trayIcon []byte

// writeTrayIcon puts the icon into dir as <app ID>.png, where panels find
// it through IconThemePath.
func writeTrayIcon(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, appID+".png")
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, trayIcon) {
		return nil
	}
	tmp, err := os.CreateTemp(dir, ".tray-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // no-op after the rename
	if _, err := tmp.Write(trayIcon); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// traySync is how often the menu picks up changes made in the window.
const traySync = 5 * time.Second

// trayActions is what the tray menu does; runAgent connects them.
type trayActions struct {
	next     func(ctx context.Context) error
	previous func(ctx context.Context) error
	hide     func(ctx context.Context) error
	favorite func(ctx context.Context) error
	// showFetching receives the function that relabels "Next wallpaper"
	// while a change waits for new images.
	showFetching func(f func(waiting bool))
	rotating     func(ctx context.Context) (bool, error)
	setRotating  func(ctx context.Context, on bool) error
	// update returns the newer version that is available, or "".
	update func(ctx context.Context) (string, error)
	// language returns the language of the menu; it follows a change in
	// the window within traySync.
	language func() string
	open     func() error
	about    func() error
}

// runTray shows the icon and its menu until ctx ends or the user chooses
// Quit, which calls quit. It blocks, and runs on the main goroutine (the
// Windows tray will need that).
//
// Without a tray host (GNOME without the AppIndicator extension), the
// icon is simply not shown; systray registers again when a host appears.
func runTray(ctx context.Context, log *slog.Logger, iconDir string, act trayActions, quit func()) {
	setTrayIconBeforeRun(log, iconDir)

	systray.Run(func() {
		setTrayIconOnReady()
		systray.SetTitle("Kisetsu")
		systray.SetTooltip("Kisetsu")
		// The items get their texts from label, in the menu's language.
		previous := systray.AddMenuItem("", "")
		next := systray.AddMenuItem("", "")
		systray.AddSeparator()
		favorite := systray.AddMenuItem("", "")
		hide := systray.AddMenuItem("", "")
		systray.AddSeparator()
		rotate := systray.AddMenuItemCheckbox("", "", false)
		systray.AddSeparator()
		open := systray.AddMenuItem("", "")
		update := systray.AddMenuItem("", "")
		update.Hide()
		about := systray.AddMenuItem("", "")
		systray.AddSeparator()
		quitItem := systray.AddMenuItem("", "")

		// mu guards what label reads; showFetching calls it from the
		// rotation's goroutine.
		var mu sync.Mutex
		lang, waiting, shownUpdate := "", false, ""
		label := func() {
			trayText := func(msg string, args ...any) string { return i18n.T(lang, msg, args...) }
			previous.SetTitle(trayText("Previous wallpaper"))
			previous.SetTooltip(trayText("Go back to the wallpaper before this one"))
			if waiting {
				next.SetTitle(trayText("Fetching new images…"))
			} else {
				next.SetTitle(trayText("Next wallpaper"))
			}
			next.SetTooltip(trayText("Change the wallpaper now"))
			favorite.SetTitle(trayText("Add to favorites"))
			favorite.SetTooltip(trayText("Add this wallpaper to the Favorites collection"))
			hide.SetTitle(trayText("Don't show again"))
			hide.SetTooltip(trayText("Never show this wallpaper again, and change to the next"))
			rotate.SetTitle(trayText("Change automatically"))
			rotate.SetTooltip(trayText("Turn automatic rotation on or off"))
			open.SetTitle(trayText("Open Kisetsu"))
			open.SetTooltip(trayText("Open the Kisetsu window"))
			update.SetTitle(trayText("Version %s is available…", shownUpdate))
			update.SetTooltip(trayText("Open About Kisetsu, which links to the new version"))
			about.SetTitle(trayText("About Kisetsu"))
			about.SetTooltip(trayText("Version, author and licenses"))
			quitItem.SetTitle(trayText("Quit"))
			quitItem.SetTooltip(trayText("Close Kisetsu and stop changing the wallpaper until you open it or log in again"))
		}
		if act.showFetching != nil {
			act.showFetching(func(w bool) {
				mu.Lock()
				defer mu.Unlock()
				waiting = w
				label()
			})
		}

		refresh := func() {
			mu.Lock()
			defer mu.Unlock()
			relabel := false
			if l := act.language(); l != lang {
				lang, relabel = l, true
			}
			if v, err := act.update(ctx); err == nil && v != shownUpdate {
				shownUpdate, relabel = v, true
				if v == "" {
					update.Hide()
				} else {
					update.Show()
				}
			}
			if relabel {
				label()
			}
			on, err := act.rotating(ctx)
			if err != nil {
				return
			}
			if on {
				rotate.Check()
			} else {
				rotate.Uncheck()
			}
		}
		refresh()

		go func() {
			ticker := time.NewTicker(traySync)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					systray.Quit()
					return
				case <-ticker.C:
					refresh()
				case <-next.ClickedCh:
					next.Disable()
					go func() {
						defer next.Enable()
						if err := act.next(ctx); err != nil && !errors.Is(err, rotation.ErrLocked) {
							log.Warn("wallpaper change from the tray failed", "err", err)
						}
					}()
				case <-previous.ClickedCh:
					previous.Disable()
					go func() {
						defer previous.Enable()
						err := act.previous(ctx)
						if err != nil && !errors.Is(err, rotation.ErrLocked) && !errors.Is(err, rotation.ErrNoPrevious) {
							log.Warn("previous wallpaper from the tray failed", "err", err)
						}
					}()
				case <-favorite.ClickedCh:
					if err := act.favorite(ctx); err != nil {
						log.Warn("adding the wallpaper to favorites from the tray failed", "err", err)
					}
				case <-hide.ClickedCh:
					hide.Disable()
					go func() {
						defer hide.Enable()
						if err := act.hide(ctx); err != nil && !errors.Is(err, rotation.ErrLocked) {
							log.Warn("hiding the wallpaper from the tray failed", "err", err)
						}
					}()
				case <-rotate.ClickedCh:
					if err := act.setRotating(ctx, !rotate.Checked()); err != nil {
						log.Warn("rotation not changed from the tray", "err", err)
					}
					refresh()
				case <-open.ClickedCh:
					if err := act.open(); err != nil {
						log.Warn("window not opened from the tray", "err", err)
					}
				case <-update.ClickedCh:
					if err := act.about(); err != nil {
						log.Warn("About not opened from the tray", "err", err)
					}
				case <-about.ClickedCh:
					if err := act.about(); err != nil {
						log.Warn("About not opened from the tray", "err", err)
					}
				case <-quitItem.ClickedCh:
					log.Info("quit from the tray")
					quit()
				}
			}
		}()
	}, func() {})
}
