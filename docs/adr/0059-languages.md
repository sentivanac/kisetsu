# ADR 0059: Languages

- **Status:** accepted
- **Date:** 2026-12-01

## Context

Kisetsu speaks only English. Its author and first users speak Serbian,
and the program is small enough that translating it is mostly a matter
of moving its texts into one place.

## Decision

English and Serbian (Latin script) at first. Japanese is welcome later;
its only extra cost is a font with Japanese characters for the date on
the wallpaper, because the Go fonts have none.

- **What is translated:** what the user sees: the window, the tray menu,
  the date on the wallpaper, the messages that reach the window and the
  window shown when the library is from a newer version. The log, the
  command line, the documentation and the database stay in English.
- **Which language:** the one chosen in About Kisetsu, else the system's
  when Kisetsu speaks it, else English. On Linux the system's language is
  the first known one of `LANGUAGE`, then `LC_ALL`, `LC_MESSAGES` or
  `LANG`, as gettext reads them; on Windows the user's display
  languages. Serbian in either script (`sr_RS`, `sr_RS@latin`,
  `sr-Latn-RS`) is shown in Latin. The choice is the setting
  `ui.language` (`""` follows the system), so the agent can read it too.
- **No library.** `internal/i18n` resolves the language for Go. The
  window has a small `t(key, vars)` with `{name}` placeholders and plural
  forms chosen by `Intl.PluralRules` (Serbian has three: 1 slika,
  2 slike, 5 slika), and `rich` for a link or `<code>` inside a sentence.
  The English catalog defines the keys; TypeScript refuses another
  catalog with a key missing or extra, and a test checks that every
  translation uses the same placeholders and plural forms.
- **Go's messages** stay written in English where they are made, and the
  English text is the key of `internal/i18n`'s catalog (`serbian.go`),
  as in gettext: errors are written beside the code that fails, often
  with values. An `apperr.Error` keeps its format and arguments
  (`apperr.Newf`) and is translated when it is sent to the window, in
  the language of that moment. The tray, the date on the wallpaper and
  the messages drawn instead of the text file use `i18n.T` with the
  language read from the settings; the tray looks again every 5 seconds,
  so it follows a change in the window. A message that travels with
  data, such as a license notice or a source's warning, is marked with
  `i18n.Mark` and translated by the window, which receives Go's catalog
  with the language. A test parses the Go source and checks that every
  message passed to `i18n.T`, `i18n.Mark`, `apperr.New` or `apperr.Newf`
  is translated, that no translation is left over, and that each keeps
  the `%` verbs of its message.
- **Favorites** is named in the language spoken when it is made
  ("Omiljene"); a collection with the name in any language counts.
- **The window for a newer library** cannot read the library, so it
  uses the system's language.
- **The window waits** for the language before it shows anything, so it
  does not flash in English. A change in About applies at once, through
  the event `language:changed`.
- **Serbian style:** buttons and menu items are short commands (Zatvori,
  Preuzmi), as in GNOME and LibreOffice; sentences address the user
  formally. Product names (Update Manager, Wallhaven) stay as they are.

## Consequences

- Every new text needs a key and its Serbian translation in the same
  change; the type check fails otherwise.
- Translations are checked by reading them in the window: a test cannot
  tell a good one from a bad one.

## Alternatives considered

- **i18next or FormatJS.** Complete, but tens of kilobytes and their
  own formats for what a page of code does here.
- **gettext `.po` files.** Familiar to translators, but they need tools
  in the build for both Go and TypeScript, and lose the type check.
- **The browser's language in the window.** Simpler, but the tray and the
  wallpaper, drawn by Go, must agree with the window.

## Verification

Go and TypeScript tests for the language of locale names, the choice,
the setting, placeholders and Serbian plural forms, the Serbian date,
errors sent to the window in Serbian and Favorites made as "Omiljene".
The real window started with `LANG=sr_RS.UTF-8` showed About and the
Search tab in Serbian, with "Jezik sistema (Srpski)".
