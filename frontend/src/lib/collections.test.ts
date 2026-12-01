import {describe, expect, it} from 'vitest';
import {translator} from './locales';
import {cleanCollectionName, collectionCount, collectionNameError, maxCollectionName} from './collections';

const t = translator('en');

const existing = [
    {id: 1, name: 'Autumn'},
    {id: 2, name: 'Edo period'},
];

describe('cleanCollectionName', () => {
    it('collapses whitespace', () => {
        expect(cleanCollectionName('  Edo \t  period ')).toBe('Edo period');
    });
});

describe('collectionNameError', () => {
    it('accepts new names', () => {
        expect(collectionNameError(t, 'Winter', existing)).toBeNull();
        expect(collectionNameError(t, '季'.repeat(maxCollectionName), existing)).toBeNull(); // characters, not bytes
    });

    it('rejects empty, long and taken names', () => {
        expect(collectionNameError(t, '   ', existing)).toMatch(/Enter a name/);
        expect(collectionNameError(t, 'x'.repeat(maxCollectionName + 1), existing)).toMatch(/at most/);
        expect(collectionNameError(t, 'AUTUMN', existing)).toMatch(/already exists/);
        expect(collectionNameError(t, ' edo   PERIOD ', existing)).toMatch(/already exists/);
    });

    it('names the kind of item in the message', () => {
        expect(collectionNameError(t, 'Autumn', existing, 0, 'search')).toBe('A saved search with this name already exists.');
    });

    it('lets a collection keep its own name in another case', () => {
        expect(collectionNameError(t, 'autumn', existing, 1)).toBeNull();
        expect(collectionNameError(t, 'autumn', existing, 2)).toMatch(/already exists/);
    });
});

describe('collectionCount', () => {
    it('pluralizes', () => {
        expect(collectionCount(t, 0)).toBe('0 images');
        expect(collectionCount(t, 1)).toBe('1 image');
        expect(collectionCount(t, 12)).toBe('12 images');
    });
});
