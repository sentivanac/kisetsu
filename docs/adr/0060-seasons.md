# ADR 0060: The seasons of the Japanese calendar

- **Status:** accepted
- **Date:** 2026-12-02

## Context

Kisetsu means "season". The old Japanese calendar divides the year into
24 seasons (二十四節気, sekki) of about 15 days, each named after what
happens in nature: 小雪 "Lesser Snow" in late November, 立春 "Start of
Spring" in early February. Their names are old and free to use, and the
climate they describe is close enough to that of central Europe.

## Decision

Kisetsu shows the season of today and can rotate wallpapers that suit
it. The 72 micro-seasons of five days were considered and left out: 24
seasons are easier to search for, and one short line reads better.

- **When:** a season begins when the Sun's apparent longitude reaches
  315° + 15° × its number, computed with Meeus' low-accuracy formula
  (about a quarter of an hour), in `internal/seasons`. A day belongs to
  the season that began on it or before, in the local time zone. Tests
  compare the beginnings with the published equinoxes and solstices of
  2024–2030 and the start of spring of 2025 (3 February in Japan).
- **In the window:** a card at the top of the Wallpaper tab, always
  shown: kanji, name, days, its number of 24 and the next season.
- **On the wallpaper:** one line, such as "小雪 Mali sneg", in a corner
  and in three sizes (under the clock by default), without the kanji if
  the user prefers. The agent keeps it up to date like the clock.
- **Kanji font:** the Go fonts have no kanji. Noto Sans CJK JP (SIL Open
  Font License) cut down with fonttools' `pyftsubset` to the 27 kanji of
  the names is embedded: 6.8 KB, `internal/overlay/fonts/`. The overlay
  falls back to it for characters the Go font lacks. Its license is in
  the third-party licenses and in About.
- **Images:** "Images for the season" is a rotation source. Each season
  has two or three searches that take turns over its days. They run on
  Wallhaven only, in its General category (no Anime, no People), at
  least the screen's size, with exclusions such as `-girl -barefoot
  -furry -bikini`; the user's hidden tags apply too. Every search was
  tried on Wallhaven: it finds at least a few dozen landscapes, and words
  with other meanings were replaced ("snow" finds Jon Snow, "frozen" the
  film, "lotus" the car, "ice" ice cream, "harvest" a game).
- **No new column in the database.** The images come like those of a
  saved search: Kisetsu keeps one saved search of its own and stores its
  ID in the setting `season.search`. It is left out of the user's saved
  searches. When the season changes, its images leave the search (they
  stay in Fetched until pruned, and kept ones in the library); when its
  query changes, fetching starts again at the first page. Versions
  before 0.13.0 can still open the library; they show the search as an
  ordinary one named "季節 Kisetsu".

## Consequences

- Wallhaven's tags are set by people and can be wrong: an unsuitable
  image is unlikely but possible. Hiding its tag in the preview keeps
  that kind out.
- The searches are in English and fixed in the code; a season with few
  results repeats its images more often.
- The seasons follow the northern hemisphere.

## Alternatives considered

- **The 72 micro-seasons (七十二候).** Poetic, but five days are too short
  for a search to fill, and three lines of text are too many.
- **A table of dates.** Simpler, but it ends; the formula does not.
- **A new column marking Kisetsu's saved search.** Clearer, but older
  versions could not open the library anymore.
- **The whole Japanese font.** Several megabytes for 27 characters.

## Verification

Go tests for the beginnings of the seasons, the days of each (14 to 16,
in order, over six years), the season's query and its exclusions, the
hidden saved search (left out of the list, new query from the first
page, made again when deleted), the season as rotation source, the
line on the wallpaper in Serbian and English, and the kanji drawn. The
Wallpaper tab was looked at in a browser with stub data, and the line
drawn by the overlay on two sample wallpapers.
