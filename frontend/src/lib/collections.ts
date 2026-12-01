// Helpers for collections; the rules match internal/library.

import type {T} from './locales';

export const maxCollectionName = 100;

// cleanCollectionName collapses whitespace like the backend does.
export function cleanCollectionName(name: string): string {
    return name.trim().split(/\s+/).filter(Boolean).join(' ');
}

// collectionNameError returns why a name cannot be used, or null if it can.
// Names are compared case-insensitively, like in the database. The same
// rules apply to saved searches; kind names them in the message.
export function collectionNameError(
    t: T,
    name: string,
    existing: {id: number; name: string}[],
    ownID = 0,
    kind: 'collection' | 'search' = 'collection',
): string | null {
    const clean = cleanCollectionName(name);
    if (clean === '') return t('names.empty');
    if ([...clean].length > maxCollectionName) return t('names.tooLong', {max: maxCollectionName});
    const lower = clean.toLocaleLowerCase();
    if (existing.some((c) => c.id !== ownID && c.name.toLocaleLowerCase() === lower)) {
        return t(kind === 'search' ? 'names.takenSearch' : 'names.takenCollection');
    }
    return null;
}

// collectionCount is the short image count shown next to a collection.
export function collectionCount(t: T, images: number): string {
    return t('common.images', {count: images});
}
