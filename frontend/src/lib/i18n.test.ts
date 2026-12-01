import {describe, expect, it} from 'vitest';
import {createElement} from 'react';
import {format, formatRich, matchLanguage, placeholders} from './i18n';
import {catalogs} from './locales';
import {en} from './locales/en';

describe('format', () => {
    it('fills in placeholders and leaves unknown ones visible', () => {
        expect(format('en', 'Version {version}', {version: '1.2.0'})).toBe('Version 1.2.0');
        expect(format('en', 'Hello {name}', {})).toBe('Hello {name}');
    });

    it('chooses the plural form by count', () => {
        const images = {one: '{count} slika', few: '{count} slike', other: '{count} slika'};
        expect(format('sr', images, {count: 1})).toBe('1 slika');
        expect(format('sr', images, {count: 3})).toBe('3 slike');
        expect(format('sr', images, {count: 5})).toBe('5 slika');
        expect(format('sr', images, {count: 21})).toBe('21 slika');
        expect(format('sr', images, {count: 24})).toBe('24 slike');
        expect(format('sr', images, {count: 12})).toBe('12 slika');
        // English has no "few"; a missing form falls back to other.
        expect(format('en', {one: '{count} image', other: '{count} images'}, {count: 3})).toBe('3 images');
        expect(format('en', {one: 'one image', other: 'images'})).toBe('images');
    });
});

describe('formatRich', () => {
    it('puts elements between the text', () => {
        const code = createElement('code', null, 'sudo apt upgrade');
        expect(formatRich('en', 'or {command}.', {command: code})).toEqual(['or ', code, '.']);
    });
});

describe('matchLanguage', () => {
    it('matches a tag to a supported language', () => {
        expect(matchLanguage('sr-Latn-RS', ['en', 'sr'])).toBe('sr');
        expect(matchLanguage('en_US', ['en', 'sr'])).toBe('en');
        expect(matchLanguage('ja', ['en', 'sr'])).toBe('');
    });
});

describe('catalogs', () => {
    it('use the same placeholders as English', () => {
        for (const [lang, messages] of Object.entries(catalogs)) {
            for (const key of Object.keys(en) as (keyof typeof en)[]) {
                expect([lang, key, placeholders(messages[key])]).toEqual([lang, key, placeholders(en[key])]);
            }
        }
    });
});
