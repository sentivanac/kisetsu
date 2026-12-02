import {ReactNode} from 'react';

// Messages and their formatting (ADR 0059). A message is a string with
// {name} placeholders, or plural forms chosen by {count}.

// Plural forms, as Intl.PluralRules names them: English uses one and
// other, Serbian one, few and other.
export interface Plural {
    one: string;
    few?: string;
    other: string;
}

export type Message = string | Plural;

export type Vars = Record<string, string | number>;

// The languages the window can speak. Their names are written in the
// language itself, so each can be found whatever is shown.
export const languageNames: Record<string, string> = {
    en: 'English',
    sr: 'Srpski',
};

// intlLocale is the locale for Intl formats of a language: Serbian is
// written in Latin script, which "sr" alone is not (it gives Cyrillic).
export function intlLocale(lang: string): string {
    return lang === 'sr' ? 'sr-Latn' : lang;
}

// pick chooses the plural form for count; a missing form falls back to
// other.
function pick(lang: string, msg: Message, count: unknown): string {
    if (typeof msg === 'string') return msg;
    const form = typeof count === 'number' ? new Intl.PluralRules(lang).select(count) : 'other';
    return (msg as unknown as Record<string, string | undefined>)[form] ?? msg.other;
}

const placeholder = /\{(\w+)\}/g;

// format fills in the placeholders. One without a value stays as it is,
// so a mistake shows instead of hiding.
export function format(lang: string, msg: Message, vars: Vars = {}): string {
    return pick(lang, msg, vars.count).replace(placeholder, (whole, name: string) =>
        name in vars ? String(vars[name]) : whole,
    );
}

// formatRich is format with elements as values, such as a link or <code>
// inside a sentence.
export function formatRich(lang: string, msg: Message, vars: Record<string, ReactNode>): ReactNode[] {
    const parts = pick(lang, msg, vars.count).split(placeholder);
    // split puts the captured names at the odd places.
    return parts.map((part, i) => (i % 2 === 0 ? part : part in vars ? vars[part] : `{${part}}`));
}

// placeholders lists the names a message uses, in every plural form.
export function placeholders(msg: Message): string[] {
    const texts = typeof msg === 'string' ? [msg] : Object.values(msg);
    const names = new Set<string>();
    for (const text of texts) {
        for (const m of (text as string).matchAll(placeholder)) names.add(m[1]);
    }
    return [...names].sort();
}

// matchLanguage returns the supported language of a tag such as "sr-RS",
// or "".
export function matchLanguage(tag: string, supported: string[]): string {
    const lang = tag.toLowerCase().split(/[-_.@]/)[0];
    return supported.includes(lang) ? lang : '';
}
