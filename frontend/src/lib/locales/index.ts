import {format, Vars} from '../i18n';
import {en, Key, Messages} from './en';
import {sr} from './sr';

export type {Key, Messages} from './en';

// catalogs holds every language the window speaks; the Go side lists the
// same ones (internal/i18n).
export const catalogs: Record<string, Messages> = {en, sr};

// T returns the text of a message in one language.
export type T = (key: Key, vars?: Vars) => string;

// translator returns T for lang, or for English when lang is unknown.
export function translator(lang: string): T {
    const known = catalogs[lang] ? lang : 'en';
    const messages = catalogs[known];
    return (key, vars) => format(known, messages[key], vars);
}
