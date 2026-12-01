import {useState} from 'react';
import {main} from '../../wailsjs/go/models';
import {NameForm} from './NameForm';
import {useI18n} from './LanguageProvider';

interface Props {
    saved: main.SavedSearch[];
    // The saved search last run from this bar, if the form still shows it.
    activeID: number | null;
    // Suggested name for saving the current search.
    suggestedName: string;
    canSave: boolean;
    onRun: (saved: main.SavedSearch) => void;
    onSave: (name: string) => Promise<void>;
    onRename: (id: number, name: string) => Promise<void>;
    onDelete: (id: number) => void;
}

type Mode = 'idle' | 'saving' | 'renaming' | 'confirmDelete';

// SavedSearchBar runs, saves and manages saved searches.
export function SavedSearchBar({saved, activeID, suggestedName, canSave, onRun, onSave, onRename, onDelete}: Props) {
    const {t} = useI18n();
    const [mode, setMode] = useState<Mode>('idle');
    const active = saved.find((s) => s.id === activeID);

    return (
        <div className="saved-searches">
            <div className="collection-list" role="group" aria-label={t('saved.title')}>
                {saved.length > 0 && <span className="muted small">{t('saved.label')}</span>}
                {saved.map((s) => (
                    <button
                        key={s.id}
                        type="button"
                        className="chip"
                        aria-pressed={s.id === activeID}
                        title={s.query.text || t('saved.popular')}
                        onClick={() => {
                            setMode('idle');
                            onRun(s);
                        }}
                    >
                        {s.name}
                    </button>
                ))}
                {mode !== 'saving' && (
                    <button type="button" className="chip chip-add" onClick={() => setMode('saving')} disabled={!canSave}>
                        {t('saved.save')}
                    </button>
                )}
            </div>

            {mode === 'saving' && (
                <NameForm
                    label={t('saved.name')}
                    submitLabel={t('common.save')}
                    initial={suggestedName}
                    existing={saved}
                    kind="search"
                    onSubmit={(name) => onSave(name).then(() => setMode('idle'))}
                    onCancel={() => setMode('idle')}
                />
            )}

            {active && mode === 'idle' && (
                <div className="collection-tools">
                    <button type="button" className="btn secondary" onClick={() => setMode('renaming')}>
                        {t('common.rename')}
                    </button>
                    <button type="button" className="btn secondary" onClick={() => setMode('confirmDelete')}>
                        {t('saved.deleteAsk')}
                    </button>
                </div>
            )}
            {active && mode === 'renaming' && (
                <NameForm
                    label={t('common.newNameFor', {name: active.name})}
                    submitLabel={t('common.rename')}
                    initial={active.name}
                    existing={saved}
                    ownID={active.id}
                    kind="search"
                    onSubmit={(name) => onRename(active.id, name).then(() => setMode('idle'))}
                    onCancel={() => setMode('idle')}
                />
            )}
            {active && mode === 'confirmDelete' && (
                <div className="confirm" role="group" aria-label={t('common.confirmDelete')}>
                    <p>{t('saved.deleteQuestion', {name: active.name})}</p>
                    <div className="download-row">
                        <button
                            type="button"
                            className="btn danger"
                            onClick={() => {
                                setMode('idle');
                                onDelete(active.id);
                            }}
                        >
                            {t('saved.delete')}
                        </button>
                        <button type="button" className="btn secondary" onClick={() => setMode('idle')} autoFocus>
                            {t('common.keep')}
                        </button>
                    </div>
                </div>
            )}
        </div>
    );
}
