import {describe, expect, it} from 'vitest';
import {translator} from './locales';
import {
    clockSizes,
    corners,
    intervalLabel,
    parseSourceKey,
    relativeTime,
    seasonDates,
    sourceKey,
    styleSize,
    styles,
} from './rotation';

const t = translator('en');

describe('intervalLabel', () => {
    it('names the offered intervals', () => {
        expect(intervalLabel(t, '15m')).toBe('Every 15 minutes');
        expect(intervalLabel(t, '24h')).toBe('Once a day');
        expect(intervalLabel(t, '7m')).toBe('7m');
    });
});

describe('relativeTime', () => {
    const now = new Date('2026-11-02T08:00:00Z');
    const at = (minutes: number) => new Date(now.getTime() + minutes * 60000).toISOString();

    it('describes future and past times', () => {
        expect(relativeTime(t, at(34), now)).toBe('in 34 min');
        expect(relativeTime(t, at(-5), now)).toBe('5 min ago');
        expect(relativeTime(t, at(130), now)).toBe('in 2 h 10 min');
        expect(relativeTime(t, at(180), now)).toBe('in 3 h');
        expect(relativeTime(t, at(-24 * 60), now)).toBe('1 day ago');
        expect(relativeTime(t, at(-3 * 24 * 60), now)).toBe('3 days ago');
    });

    it('handles moments and missing values', () => {
        expect(relativeTime(t, at(0), now)).toBe('in less than a minute');
        expect(relativeTime(t, new Date(now.getTime() - 20000).toISOString(), now)).toBe('just now');
        expect(relativeTime(t, '', now)).toBe('');
        expect(relativeTime(t, 'soon', now)).toBe('');
    });
});

describe('rotation source keys', () => {
    it('round-trips every kind of source', () => {
        for (const choice of [
            {collectionId: 0, savedSearchId: 0, folderId: 0, season: false},
            {collectionId: 7, savedSearchId: 0, folderId: 0, season: false},
            {collectionId: 0, savedSearchId: 3, folderId: 0, season: false},
            {collectionId: 0, savedSearchId: 0, folderId: 2, season: false},
            {collectionId: 0, savedSearchId: 0, folderId: 0, season: true},
        ]) {
            expect(parseSourceKey(sourceKey(choice))).toEqual(choice);
        }
    });

    it('falls back to the whole library for unknown keys', () => {
        const library = {collectionId: 0, savedSearchId: 0, folderId: 0, season: false};
        expect(parseSourceKey('search:x')).toEqual(library);
        expect(parseSourceKey('album:4')).toEqual(library);
        expect(parseSourceKey('folder:-1')).toEqual(library);
    });
});

describe('corners', () => {
    it('offers the four corners the backend accepts', () => {
        expect(corners(t).map((c) => c.value)).toEqual(['top-left', 'top-right', 'bottom-left', 'bottom-right']);
    });
});

describe('clockSizes', () => {
    it('offers the sizes the backend accepts', () => {
        expect(clockSizes(t).map((c) => c.value)).toEqual(['small', 'medium', 'large']);
    });
});

describe('styleSize', () => {
    it('names the size after what it changes', () => {
        expect(styleSize(t, 'oil').label).toBe('Brush');
        expect(styleSize(t, 'ascii').label).toBe('Letters');
        expect(styleSize(t, 'neon').label).toBe('Lines');
        expect(styleSize(t, 'random').label).toBe('Size');
        expect(styleSize(t, 'watercolor').label).toBe('Brush');
        expect(styleSize(t, 'pointillism').label).toBe('Dots');
        expect(styleSize(t, 'posterize').label).toBe('Shapes');
        expect(styleSize(t, 'emboss').options.map((o) => o.label)).toEqual(['Shallow', 'Medium', 'Deep']);
    });

    it('offers the same three sizes for every style', () => {
        for (const s of styles(t).filter((s) => s.value !== 'none')) {
            expect(styleSize(t, s.value).options.map((o) => o.value)).toEqual(['small', 'medium', 'large']);
        }
    });
});

describe('seasonDates', () => {
    it('shows the days of a season in the language', () => {
        expect(seasonDates('en', '2026-11-22', '2026-12-06')).toBe('Nov 22 – Dec 6');
        expect(seasonDates('sr', '2026-11-22', '2026-12-06')).toMatch(/^22\. nov\.? – 6\. dec\.?$/);
    });
});
