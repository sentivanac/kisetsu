// Formatting for the Wallpaper tab.

import type {Key, T} from './locales';
import {intlLocale} from './i18n';

const intervalLabels: Record<string, Key> = {
    '15m': 'rotation.every15m',
    '30m': 'rotation.every30m',
    '1h': 'rotation.every1h',
    '3h': 'rotation.every3h',
    '24h': 'rotation.every24h',
};

export function intervalLabel(t: T, interval: string): string {
    const key = intervalLabels[interval];
    return key ? t(key) : interval;
}

// Option is one choice of a <select>.
export interface Option<V = string> {
    value: V;
    label: string;
}

const options = <V,>(t: T, list: [V, Key][]): Option<V>[] => list.map(([value, key]) => ({value, label: t(key)}));

// relativeTime describes an RFC 3339 time relative to now, e.g.
// "in 34 min", "5 min ago", "in 2 h 10 min". It returns "" for an empty or
// unreadable time.
export function relativeTime(t: T, rfc3339: string, now: Date = new Date()): string {
    if (!rfc3339) return '';
    const at = new Date(rfc3339);
    if (Number.isNaN(at.getTime())) return '';

    const diffMs = at.getTime() - now.getTime();
    // Decide the direction before rounding: Math.round(-0.3) is -0, and
    // -0 >= 0 is true.
    if (Math.abs(diffMs) < 30_000) return t(diffMs >= 0 ? 'time.soon' : 'time.justNow');
    const diffMin = Math.round(diffMs / 60000);
    const abs = Math.max(1, Math.abs(diffMin));

    let span: string;
    if (abs < 60) {
        span = t('time.minutes', {count: abs});
    } else if (abs < 24 * 60) {
        const hours = Math.floor(abs / 60);
        const minutes = abs % 60;
        span = minutes === 0 ? t('time.hours', {count: hours}) : t('time.hoursMinutes', {hours, minutes});
    } else {
        span = t('time.days', {count: Math.round(abs / (24 * 60))});
    }
    return t(diffMin > 0 ? 'time.in' : 'time.ago', {span});
}

// clockTime formats an RFC 3339 time as a local time of day.
export function clockTime(rfc3339: string, locale?: string): string {
    const t = new Date(rfc3339);
    if (!rfc3339 || Number.isNaN(t.getTime())) return '';
    return t.toLocaleTimeString(locale && intlLocale(locale), {hour: '2-digit', minute: '2-digit'});
}

// Rotation source as one <select> value: "library", "collection:7",
// "search:3", "folder:2" or "season".
export interface SourceChoice {
    collectionId: number;
    savedSearchId: number;
    folderId: number;
    season: boolean;
}

const noSource: SourceChoice = {collectionId: 0, savedSearchId: 0, folderId: 0, season: false};

export function sourceKey(s: Partial<SourceChoice>): string {
    if (s.season) return 'season';
    if (s.folderId) return `folder:${s.folderId}`;
    if (s.savedSearchId) return `search:${s.savedSearchId}`;
    if (s.collectionId) return `collection:${s.collectionId}`;
    return 'library';
}

export function parseSourceKey(key: string): SourceChoice {
    if (key === 'season') return {...noSource, season: true};
    const [kind, raw] = key.split(':');
    const id = Number(raw);
    if (Number.isInteger(id) && id > 0) {
        if (kind === 'search') return {...noSource, savedSearchId: id};
        if (kind === 'collection') return {...noSource, collectionId: id};
        if (kind === 'folder') return {...noSource, folderId: id};
    }
    return {...noSource};
}

// seasonDates is the days of a season, such as "22. nov – 6. dec" or
// "Nov 22 – Dec 6", from YYYY-MM-DD dates.
export function seasonDates(lang: string, from: string, until: string): string {
    return `${shortDate(lang, from)} – ${shortDate(lang, until)}`;
}

// shortDate is a day and a month, such as "7. dec" or "Dec 7".
export function shortDate(lang: string, day: string): string {
    const [y, m, d] = day.split('-').map(Number);
    if (!y || !m || !d) return day;
    return new Intl.DateTimeFormat(intlLocale(lang), {day: 'numeric', month: 'short'}).format(new Date(y, m - 1, d));
}

// Corners for text on the wallpaper, in the order offered.
export const corners = (t: T) =>
    options(t, [
        ['top-left', 'corner.topLeft'],
        ['top-right', 'corner.topRight'],
        ['bottom-left', 'corner.bottomLeft'],
        ['bottom-right', 'corner.bottomRight'],
    ]);

// Text sizes (the clock, the text file), in the order offered.
export const clockSizes = (t: T) =>
    options(t, [
        ['small', 'size.small'],
        ['medium', 'size.medium'],
        ['large', 'size.large'],
    ]);

// Strengths of an effect on the wallpaper, in the order offered.
export const effectLevels = (t: T) =>
    options(t, [
        ['off', 'effect.off'],
        ['light', 'effect.light'],
        ['medium', 'effect.medium'],
        ['strong', 'effect.strong'],
    ]);

// Colors of the wallpaper, in the order offered.
export const tones = (t: T) =>
    options(t, [
        ['original', 'tone.original'],
        ['black-and-white', 'tone.blackAndWhite'],
        ['sepia', 'tone.sepia'],
    ]);

// Styles of the wallpaper (ADR 0058), in the order offered.
export const styles = (t: T) =>
    options(t, [
        ['none', 'style.none'],
        ['oil', 'style.oil'],
        ['mosaic', 'style.mosaic'],
        ['neon', 'style.neon'],
        ['pencil', 'style.pencil'],
        ['ascii', 'style.ascii'],
        ['emboss', 'style.emboss'],
        ['pointillism', 'style.pointillism'],
        ['posterize', 'style.posterize'],
        ['watercolor', 'style.watercolor'],
        ['random', 'style.random'],
    ]);

// styleSize names a style's size setting after what it changes, with its
// three values. Each has its own keys: in Serbian the values agree with
// the name (četka mala, tačke male, oblici mali).
export function styleSize(t: T, style: string): {label: string; options: Option[]} {
    const what = styleSizeNames[style] ?? 'lines';
    return {
        label: t(`styleSize.${what}`),
        options: (['small', 'medium', 'large'] as const).map((value) => ({
            value,
            label: t(`styleSize.${what}.${value}`),
        })),
    };
}

const styleSizeNames: Record<string, StyleSizeName> = {
    oil: 'brush',
    watercolor: 'brush',
    pointillism: 'dots',
    posterize: 'shapes',
    mosaic: 'tiles',
    ascii: 'letters',
    emboss: 'depth',
    random: 'size',
};

type StyleSizeName = 'brush' | 'dots' | 'shapes' | 'tiles' | 'letters' | 'depth' | 'size' | 'lines';

// How much of a style is shown over the original picture.
export const styleMixes: Option<number>[] = [
    {value: 100, label: '100 %'},
    {value: 75, label: '75 %'},
    {value: 50, label: '50 %'},
];
