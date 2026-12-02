// Formatting helpers for the library view.

import {formatFileSize} from './images';
import type {T} from './locales';
import {intlLocale} from './i18n';

// libraryStatsLabel summarizes the library, e.g. "42 images · 186 MB".
export function libraryStatsLabel(t: T, lang: string, stats: {images: number; bytes: number}): string {
    if (stats.images === 0) return t('library.noImages');
    const count = t('common.images', {count: stats.images});
    const size = formatFileSize(stats.bytes, lang);
    return size ? `${count} · ${size}` : count;
}

// formatAddedDate turns an RFC 3339 timestamp into a short local date,
// or "" if it cannot be read.
export function formatAddedDate(rfc3339: string, locale?: string): string {
    const date = new Date(rfc3339);
    if (Number.isNaN(date.getTime())) return '';
    return date.toLocaleDateString(locale && intlLocale(locale), {year: 'numeric', month: 'short', day: 'numeric'});
}

// removeItem returns the list without the item with the given ID, and the
// index of the item that should be selected next (or null if none remain).
export function removeItem<T extends {id: number}>(items: T[], id: number): {items: T[]; next: number | null} {
    const index = items.findIndex((item) => item.id === id);
    if (index < 0) return {items, next: null};
    const rest = [...items.slice(0, index), ...items.slice(index + 1)];
    if (rest.length === 0) return {items: rest, next: null};
    return {items: rest, next: Math.min(index, rest.length - 1)};
}

// fetchedStatsLabel shows the space fetched images use against the limit,
// e.g. "12 images · 84 MB of 200 MB".
export function fetchedStatsLabel(
    t: T,
    lang: string,
    stats: {images: number; bytes: number; maxBytes: number},
): string {
    return t('library.fetchedStats', {
        images: t('common.images', {count: stats.images}),
        used: formatFileSize(stats.bytes, lang) || '0 B',
        max: formatFileSize(stats.maxBytes, lang),
    });
}

// folderSyncLabel says what reading a folder found, such as
// "312 images. 3 new, 1 gone since last time."
export function folderSyncLabel(t: T, r: {
    folder: {images: number};
    added: number;
    updated: number;
    removed: number;
    skipped: number;
}): string {
    const parts = [t('folders.syncImages', {images: t('common.images', {count: r.folder.images})})];
    const changes: string[] = [];
    if (r.added) changes.push(t('folders.added', {count: r.added}));
    if (r.updated) changes.push(t('folders.changed', {count: r.updated}));
    if (r.removed) changes.push(t('folders.removed', {count: r.removed}));
    if (changes.length) parts.push(t('folders.changes', {changes: changes.join(', ')}));
    if (r.skipped) parts.push(t('folders.unreadable', {count: r.skipped}));
    return parts.join(' ');
}
