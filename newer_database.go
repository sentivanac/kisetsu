package main

import (
	"context"
	"fmt"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	goruntime "runtime"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/sentivanac/kisetsu/internal/appinfo"
	"github.com/sentivanac/kisetsu/internal/config"
	"github.com/sentivanac/kisetsu/internal/i18n"
)

// releasesURL is where every version can be downloaded.
const releasesURL = appinfo.ProjectURL + "/releases"

// showNewerDatabase opens a small window that says the library belongs to
// a newer Kisetsu and how to get it. It is shown instead of the main
// window, without the library, which is left as it is.
func showNewerDatabase() error {
	// The library cannot be read, so neither can the language chosen in
	// it: the system's is used.
	page := newerDatabasePage(goruntime.GOOS, i18n.Resolve("", systemLanguage()), appinfo.Version)
	gpuPolicy, _ := parseGPUPolicy(os.Getenv(gpuPolicyEnv))
	win := &windows.Options{}
	if paths, err := config.DefaultPaths(); err == nil {
		win.WebviewUserDataPath = filepath.Join(paths.Cache, "webview")
	}
	var ctx context.Context
	return wails.Run(&options.App{
		Title:         appinfo.Name,
		Width:         560,
		Height:        380,
		DisableResize: true,
		AssetServer: &assetserver.Options{
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				io.WriteString(w, page)
			}),
		},
		BackgroundColour: &options.RGBA{R: 24, G: 24, B: 27, A: 1},
		Linux:            &linux.Options{WebviewGpuPolicy: gpuPolicy, ProgramName: appID, Icon: windowIcon},
		Windows:          win,
		OnStartup:        func(c context.Context) { ctx = c },
		// Started again, it shows this window instead of another one.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: appID,
			OnSecondInstanceLaunch: func(options.SecondInstanceData) {
				if ctx != nil {
					runtime.WindowUnminimise(ctx)
					runtime.WindowShow(ctx)
				}
			},
		},
	})
}

// newerDatabasePage is the window's page. Its buttons use Wails' runtime,
// which the page loads itself (Wails adds it only to pages from Assets);
// the text says the same without them.
func newerDatabasePage(goos, lang, version string) string {
	// pageText is a message in lang as HTML, with HTML args.
	pageText := func(msg string, args ...any) string {
		return fmt.Sprintf(html.EscapeString(i18n.T(lang, msg)), args...)
	}
	how := pageText("Download the newest version from the releases page:")
	if goos == "linux" {
		how = pageText("If you added Kisetsu's APT repository, update it with your system's updates or with %s. "+
			"Otherwise download the newest version from the releases page:",
			"<code>sudo apt update &amp;&amp; sudo apt upgrade</code>")
	}
	r := strings.NewReplacer(
		"{lang}", html.EscapeString(lang),
		"{title}", pageText("Your library is from a newer Kisetsu"),
		"{why}", pageText("It was last opened by a newer version of Kisetsu, which changed its database. "+
			"This version (%s) cannot read it, so it did not open it and changed nothing.", html.EscapeString(version)),
		"{how}", how,
		"{kept}", pageText("Your images, collections and settings are all there and come back with the newer version."),
		"{close}", pageText("Close"),
		"{open}", pageText("Open the releases page"),
		"{url}", releasesURL,
	)
	return r.Replace(`<!doctype html>
<html lang="{lang}">
<head>
<meta charset="utf-8">
<title>Kisetsu</title>
<script src="/wails/ipc.js"></script>
<script src="/wails/runtime.js"></script>
<style>
  :root { color-scheme: dark; }
  body { margin: 0; padding: 28px 32px; background: #18181b; color: #e4e4e7;
         font: 15px/1.5 system-ui, sans-serif; }
  h1 { font-size: 19px; margin: 0 0 12px; }
  p { margin: 0 0 12px; }
  .muted { color: #a1a1aa; }
  code, .url { font-family: ui-monospace, monospace; font-size: 13px; color: #fafafa;
               user-select: all; }
  .buttons { display: flex; gap: 8px; justify-content: flex-end; margin-top: 20px; }
  button { font: inherit; padding: 6px 14px; border-radius: 6px; border: 1px solid #3f3f46;
           background: #27272a; color: inherit; cursor: pointer; }
  button.primary { background: #2563eb; border-color: #2563eb; color: white; }
</style>
</head>
<body>
<h1>{title}</h1>
<p>{why}</p>
<p>{how}<br><span class="url">{url}</span></p>
<p class="muted">{kept}</p>
<div class="buttons">
  <button onclick="window.runtime.Quit()">{close}</button>
  <button class="primary" onclick="window.runtime.BrowserOpenURL('{url}')">{open}</button>
</div>
</body>
</html>
`)
}
