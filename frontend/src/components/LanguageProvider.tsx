import {createContext, ReactNode, useCallback, useContext, useEffect, useMemo, useState} from 'react';
import {GetLanguage, SetLanguage} from '../../wailsjs/go/main/App';
import {EventsOn} from '../../wailsjs/runtime/runtime';
import {main} from '../../wailsjs/go/models';
import {formatRich, matchLanguage} from '../lib/i18n';
import {catalogs, Key, T, translator} from '../lib/locales';

interface I18n {
    // lang is the language spoken, such as "sr".
    lang: string;
    state: main.LanguageState;
    t: T;
    rich: (key: Key, vars: Record<string, ReactNode>) => ReactNode;
    // goText translates a message of the Go code that arrives with data,
    // such as a license notice (ADR 0059); unknown ones stay as they are.
    goText: (message: string) => string;
    // setLanguage stores the choice; "" follows the system.
    setLanguage: (choice: string) => Promise<void>;
}

const Context = createContext<I18n | null>(null);

// When the backend cannot be asked, the browser's language is the best
// guess: WebKitGTK follows LANG, WebView2 the Windows display language.
function fallbackState(): main.LanguageState {
    const supported = Object.keys(catalogs);
    const system = matchLanguage(navigator.language, supported);
    return main.LanguageState.createFrom({choice: '', system, active: system || 'en', supported, messages: {}});
}

// LanguageProvider gives the components the language and its messages. It
// shows nothing until the language is known, so the window does not
// flash in English first.
export function LanguageProvider({children}: {children: ReactNode}) {
    const [state, setState] = useState<main.LanguageState | null>(null);

    useEffect(() => {
        const read = () => {
            GetLanguage()
                .then(setState)
                .catch(() => setState((s) => s ?? fallbackState()));
        };
        read();
        return EventsOn('language:changed', read);
    }, []);

    useEffect(() => {
        if (state) document.documentElement.lang = state.active;
    }, [state]);

    const setLanguage = useCallback(async (choice: string) => {
        setState(await SetLanguage(choice));
    }, []);

    const value = useMemo<I18n | null>(() => {
        if (!state) return null;
        const lang = catalogs[state.active] ? state.active : 'en';
        const messages = catalogs[lang];
        return {
            lang,
            state,
            t: translator(lang),
            rich: (key, vars) => formatRich(lang, messages[key], vars),
            goText: (message) => state.messages?.[message] ?? message,
            setLanguage,
        };
    }, [state, setLanguage]);

    if (!value) return null;
    return <Context.Provider value={value}>{children}</Context.Provider>;
}

// useI18n returns the language and its messages.
export function useI18n(): I18n {
    const value = useContext(Context);
    if (!value) throw new Error('useI18n outside LanguageProvider');
    return value;
}
