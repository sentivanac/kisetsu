# Changelog

All notable changes to Kisetsu are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions
follow [Semantic Versioning](https://semver.org/).

## [0.13.0] - 2026-12-02

### The seasons
- Kisetsu knows the **24 seasons of the old Japanese calendar**
  (二十四節気), each about 15 days long, such as 小雪 "Lesser Snow" from
  22 November. The Wallpaper tab shows today's season and the next one.
- **On the wallpaper:** the season in one line, such as "小雪 Lesser
  Snow", under the clock or in another corner, with or without the kanji.
- **Images for the season**, a new choice in "Images from": landscapes
  from Wallhaven that suit the season, without people, fetched like
  those of a saved search and changing with the season.

### Fixed
- In Serbian, dates such as when an image was added were written in
  Cyrillic.

## [0.12.0] - 2026-12-01

### Languages
- Kisetsu speaks **Serbian** (Latin script) as well as English: the
  window, the tray menu, the date of the clock on the wallpaper and the
  messages. It follows your system's language; **Language** in About
  Kisetsu chooses another one, and the change applies at once.
- A Favorites collection made while Kisetsu speaks Serbian is named
  "Omiljene"; an existing Favorites collection stays as it is.

### Fixed
- Deleting a collection with one image said "Its 1 image stay".

## [0.11.0] - 2026-12-01

### On the wallpaper
- Three new styles: **Pointillism** (dense dots of colour), **Posterize**
  (the picture's colours in a few flat tones) and **Watercolor** (pale
  washes on paper, darker at their edges).
- **Random** style: each image gets one of the styles except neon edges
  and pencil, and keeps it while it is shown and when it comes again.

### Window
- An older Kisetsu started on a library that a newer one has changed (for
  example after going back to an older `.deb`) now says so in a small
  window, with how to install the newest version, instead of not opening
  at all. The library is not touched.

## [0.10.0] - 2026-11-27

### On the wallpaper
- **Style**, in the Wallpaper tab under Effects (off by default): the
  picture redrawn as an oil painting, a mosaic, neon edges, a pencil
  drawing, ASCII characters or a relief (emboss). Each has three sizes
  (brush, tiles, letters, lines or depth) and a strength of 100, 75 or
  50 %, which lets the original show through. Colors, darken and the
  other effects apply on top: ASCII in black and white, or an oil
  painting in sepia.

### Install
- **APT repository**: added once, it brings new versions of Kisetsu with
  the system's updates (see the README). The `.deb` from the release page
  works as before.
- With the repository added, the notice of a new version says it is
  available in your system's updates, instead of pointing to a download.

## [0.9.0] - 2026-11-24

### Library
- **Save downloads as:** the original (as before) or a screen copy, which is
  reduced to cover the screen, not cropped.
  The arrow next to Download offers the other size for one image.
- **Get original** replaces a screen copy in your library by its
  original.
- Images that Kisetsu fetched automatically can be downloaded, from Search
  and from Library → Fetched. This replaces "Keep in my library"; when the
  download fails, the screen copy can be saved instead.
- The library database changes: earlier versions cannot open it afterwards.
- An image from a saved search that you download or add to favorites
  stays in that search's rotation. Before, it left it.

### New versions
- Kisetsu asks GitHub once a day whether a newer version exists, and tells in
  the status line, the tray menu and About Kisetsu. Nothing is downloaded or
  installed. Turn it off in About Kisetsu.

### Window
- The tabs and the status line stay visible while the page scrolls, and each
  tab keeps its place.

### Tray
- **Quit** closes the window too, and opening Kisetsu starts the background
  process again when rotation, the clock, the text or the tray icon is on.

### Fixed
- Keeping the current wallpaper or adding it to favorites removed the file
  the desktop was showing, so the desktop could show a plain background.

Tested on Linux and in a Windows 10 virtual machine.

## [0.8.1] - 2026-11-23

### Fixed
- With the clock or text on the wallpaper, a computer whose clock starts
  in the past after a restart (until it is corrected from the network)
  showed the desktop's plain background instead of the wallpaper: the
  new picture was removed as soon as it was set.
- Rotation no longer waits while the clock is behind the last change; it
  changes once and counts from there.

## [0.8.0] - 2026-11-12

### Wallpaper
- **Previous wallpaper**, in the tray menu and next to "Next wallpaper":
  back through the wallpapers Kisetsu set, one per click. Images that
  are gone or whose files are missing are skipped; "Next" then shows a
  new image, as before.
- **Don't show again**, in the tray menu, the Wallpaper tab and an
  image's preview: keeps an image out of rotation without deleting it
  (also the way out of rotation for images in your folders). The
  Wallpaper tab lists hidden images and can show them again.
- **Add to favorites**, in the tray menu, the Wallpaper tab and an
  image's preview (a heart): an ordinary "Favorites" collection, made
  the first time, that you can rotate like any collection. A fetched
  image is kept in your library when you add it.
- With a saved search as the source, "Next wallpaper" changes at once
  and fetches new images afterwards, instead of waiting up to half a
  minute for them first. Only when nothing new is left does it wait;
  the tray menu then says "Fetching new images…".
- Tested on Linux and in a Windows 10 virtual machine.

## [0.7.1] - 2026-11-12

### Fixes
- An image from one of your folders put in a collection now shows in
  that collection, and rotation from the collection uses it. Before,
  the collection counted it but did not show or rotate it.

## [0.7.0] - 2026-11-12

### Library
- **Your own folders**: add a folder of images you already have
  (Library tab → "+ Add folder"), subfolders included. Kisetsu uses the
  images where they are and never copies, changes or deletes them; new
  and removed files are picked up when the folder is opened and before
  each wallpaper change. Folder images can be set as the wallpaper, put
  in collections, and a folder can be the source of rotation. A folder
  on a drive that is not connected keeps its images until it is back.
- Tested on Linux and in a Windows 10 virtual machine, including the
  upgrade of an existing library.

## [0.6.1] - 2026-11-09

### Fixes
- Much less memory when an image is scaled to the screen: the
  background process used over 100 MB with a large image (several
  hundred MB on a 4K screen), and now uses about 20 MB. Scaling is also
  faster, and downloads and fetched images benefit too.

## [0.6.0] - 2026-11-09

### On the wallpaper
- **Effects**: darken, blur, black and white or sepia, and darker
  edges (vignette), each off by default. They make the clock, the author
  line and desktop icons easier to read on bright or busy images.
- **Text from a file**: up to 10 lines of a text file you choose, in a
  corner of the wallpaper and in three sizes, updated when the file
  changes (off by default). Kisetsu never runs commands; to show the
  output of one, let your own scheduled task write it to the file.
- Tested on Linux and in a Windows 10 virtual machine.

## [0.5.0] - 2026-11-09

### Search
- New source, **Openverse** (off by default): paintings, prints and
  photographs from the Rijksmuseum, Museums Victoria and the National
  Gallery of Denmark, and photos from the WordPress Photo Directory, all
  openly licensed or in the public domain. Only collections with files
  large enough for a wallpaper are searched.
- Under the results, "Also try:" suggests the same search with synonyms
  ("fall forest", "autumn woods" for "autumn forest") or the other
  spelling ("gray" for "grey"); a click runs it.

### Window
- **About Kisetsu**: version, author, license, links to the website and
  to bug reports, and credits. Open it by clicking the version at the
  bottom of the window, or from the tray icon's menu.

### Fixes
- The preview no longer flashes blurred for a moment after the full
  image appears.
- Quit in the tray menu no longer leaves a stopped clock on the
  wallpaper: the wallpaper is shown again without it (with the author
  and license if they are on).

## [0.4.0] - 2026-11-06

### On the wallpaper
- The image's author, license and source can be shown in a corner of the
  wallpaper (Wallpaper tab → On the wallpaper; off by default). Kisetsu
  draws them on a copy cropped to the screen; the image in the library
  is not changed.
- A clock on the wallpaper, with the date if you like, in three sizes and
  12- or 24-hour time, redrawn every minute by the background process
  (off by default). While it is on, Kisetsu keeps showing the wallpaper
  it set last.
- Tested on Windows 10, GNOME, KDE Plasma, Xfce and Cinnamon.

### Fixes
- Turning off "Show in tray" right after the background process started
  could fail with "invalid agent PID".

### Documentation
- Install: run `sudo apt update` first if `apt` says a package cannot be
  installed.

## [0.3.0] - 2026-11-05

Kisetsu now runs on **Windows 10 and 11** as well.

### Windows
- Installer for the current user, without administrator rights; it
  replaces an older version and keeps your library when Kisetsu is
  removed. Not signed yet: Windows may warn before starting it.
- Search, library, "Set as wallpaper", rotation in the background
  (started at sign-in), the tray icon and the command line work as on
  Linux.
- Files live in `%LocalAppData%\Kisetsu`.

### Fixes
- A database path containing `%`, `#` or `?` now opens correctly.
- A full log no longer stops Kisetsu from starting when another Kisetsu
  process has it open.

## [0.2.0] - 2026-11-04

### Search
- Wallhaven categories (General, Anime, People) can be turned off in the
  search form; saved searches remember them, so Fetched and rotation
  follow them too.
- The preview of a Wallhaven image lists its tags; clicking one hides
  images with that tag from all later searches, including Fetched.

### Wallpaper
- Rotation runs in a small background process, `kisetsu agent`, started
  at login, instead of a systemd timer. The next change counts from the
  last one, so a wallpaper you set by hand stays for a full interval,
  and a computer waking from sleep catches up with one change. The
  window replaces the timer of 0.1.0 the first time it opens.
- The Wallpaper tab shows whether the background process runs, and
  starts it if it does not.
- Optional tray icon with Next wallpaper, Change automatically, Open
  Kisetsu and Quit (on plain GNOME it needs the AppIndicator extension).
- Only one Kisetsu window: starting it again brings the open window to
  the front.

## [0.1.0] - 2026-11-03

The first release. Linux only (Ubuntu 22.04+, Linux Mint 21+, Debian 12+).

### Search
- Search Wallhaven (safe-for-work images only) and, when turned on,
  Wikimedia Commons at the same time; results are interleaved, and one
  source failing does not stop the others.
- Filters for minimum size, "my screen size" and orientation; `-word`
  leaves a word out.
- Saved searches.
- Previews with size, file type, source, author and license.

### Library
- Download images into a local library that works offline.
- Author, source page and license are kept for every image.
- Collections.
- Duplicate detection, including re-encoded copies of the same picture.
- Thumbnails, deletion with confirmation, disk usage.

### Wallpaper
- Set an image as the wallpaper on GNOME and KDE Plasma (X11 and
  Wayland), Xfce, MATE and Cinnamon (Linux Mint), or through Variety when
  it runs.
- Automatic rotation every 15 minutes to once a day, in random or added
  order, from the library, a collection or a saved search; it runs as a
  systemd user timer, also while the window is closed.
- From a saved search, new images are downloaded at screen size when few
  are left; they live in a 200 MB cache, and **Keep** moves one into the
  library.

### Command line
- `kisetsu rotate`, `kisetsu fetch NAME [--count N]`, `kisetsu version`.

### Packaging
- `.deb` package with menu entry, icon, manual page and the licenses of
  all included libraries.
