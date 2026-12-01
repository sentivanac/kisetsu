import {describe, expect, it} from 'vitest';
import {translator} from './locales';
import {
    applyProgress,
    downloadChoices,
    DownloadProgress,
    downloadLabel,
    downloadMessage,
    isActive,
    percent,
    screenCopySize,
} from './downloads';

const t = translator('en');

const progress = (over: Partial<DownloadProgress>): DownloadProgress => ({
    key: 'wallhaven/abc',
    state: 'downloading',
    received: 0,
    total: 0,
    ...over,
});

describe('applyProgress', () => {
    it('keeps the expected size from the queued event', () => {
        let state = applyProgress({}, progress({state: 'queued', total: 1000}));
        state = applyProgress(state, progress({received: 250}));
        expect(state['wallhaven/abc']).toMatchObject({state: 'downloading', received: 250, total: 1000});
    });

    it('keeps the received bytes while processing', () => {
        let state = applyProgress({}, progress({received: 900, total: 900}));
        state = applyProgress(state, progress({state: 'processing'}));
        expect(state['wallhaven/abc'].received).toBe(900);
    });

    it('tracks downloads independently', () => {
        let state = applyProgress({}, progress({key: 'a/1', received: 1}));
        state = applyProgress(state, progress({key: 'b/2', state: 'done', entryId: 7}));
        expect(Object.keys(state)).toEqual(['a/1', 'b/2']);
        expect(state['b/2'].entryId).toBe(7);
    });
});

describe('percent', () => {
    it('computes the share and handles unknown sizes', () => {
        expect(percent(progress({received: 250, total: 1000}))).toBe(25);
        expect(percent(progress({received: 2000, total: 1000}))).toBe(100);
        expect(percent(progress({received: 10, total: 0}))).toBeNull();
        expect(percent(progress({state: 'processing'}))).toBe(100);
    });
});

describe('isActive', () => {
    it('is true only while a download runs', () => {
        expect(isActive(progress({state: 'queued'}))).toBe(true);
        expect(isActive(progress({state: 'processing'}))).toBe(true);
        expect(isActive(progress({state: 'done'}))).toBe(false);
        expect(isActive(undefined)).toBe(false);
    });
});

describe('downloadLabel', () => {
    it('describes each state', () => {
        expect(downloadLabel(t, undefined, false)).toBe('Download');
        expect(downloadLabel(t, undefined, true)).toBe('In your library');
        expect(downloadLabel(t, progress({state: 'queued'}), false)).toBe('Waiting…');
        expect(downloadLabel(t, progress({received: 50, total: 200}), false)).toBe('Downloading 25%');
        expect(downloadLabel(t, progress({received: 50}), false)).toBe('Downloading…');
        expect(downloadLabel(t, progress({state: 'processing'}), false)).toBe('Checking image…');
        expect(downloadLabel(t, progress({state: 'duplicate'}), false)).toBe('In your library');
        expect(downloadLabel(t, progress({state: 'failed'}), false)).toBe('Try again');
        expect(downloadLabel(t, progress({state: 'canceled'}), false)).toBe('Download');
    });
});

describe('downloadMessage', () => {
    it('explains outcomes', () => {
        expect(downloadMessage(t, progress({state: 'done'}))).toBe('Saved to your library.');
        expect(downloadMessage(t, progress({state: 'done', similarIds: [3]}))).toMatch(/looks like an image/);
        expect(downloadMessage(t, progress({state: 'done', similarIds: [3, 4]}))).toMatch(/2 images/);
        expect(downloadMessage(t, progress({state: 'duplicate', entryId: 3}))).toMatch(/identical file/);
        expect(downloadMessage(t, progress({state: 'failed', error: {code: 'invalid_input', message: 'Too big.'}}))).toBe(
            'Too big.',
        );
        expect(downloadMessage(t, progress({state: 'downloading'}))).toBeNull();
        expect(downloadMessage(t, undefined)).toBeNull();
    });
});

describe('screenCopySize', () => {
    const screen = {width: 1920, height: 1080};
    it('covers the screen with the image’s aspect ratio', () => {
        expect(screenCopySize({width: 7360, height: 4912}, screen)).toEqual({width: 1920, height: 1282});
        expect(screenCopySize({width: 3000, height: 2000}, screen)).toEqual({width: 1920, height: 1280});
    });
    it('never enlarges', () => {
        expect(screenCopySize({width: 1920, height: 1080}, screen)).toBeNull();
        expect(screenCopySize({width: 4000, height: 900}, screen)).toBeNull();
        expect(screenCopySize({width: 0, height: 0}, screen)).toBeNull();
    });
});

describe('downloadChoices', () => {
    const big = {width: 7360, height: 4912};
    const copy = {width: 1920, height: 1282};
    it('puts the preferred size first', () => {
        expect(downloadChoices(t, big, copy, 'original').map((c) => c.label)).toEqual([
            'Original · 7360 × 4912',
            'Screen copy · 1920 × 1282',
        ]);
        expect(downloadChoices(t, big, copy, 'original').map((c) => c.menuLabel)).toEqual([
            'As original · 7360 × 4912',
            'As screen copy · 1920 × 1282',
        ]);
        expect(downloadChoices(t, big, copy, 'screen').map((c) => c.size)).toEqual(['screen', 'original']);
    });
    it('offers only the original of an image that fits the screen', () => {
        expect(downloadChoices(t, copy, null, 'screen').map((c) => c.size)).toEqual(['original']);
    });
    it('names no size when the original’s is unknown', () => {
        expect(downloadChoices(t, null, copy, 'original')[0].label).toBe('Original');
    });
});
