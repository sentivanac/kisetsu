import {useCallback, useEffect, useState} from 'react';
import {
    GetRotation,
    GetSeason,
    ListCollections,
    ListFolders,
    ListSavedSearches,
    FavoriteCurrentWallpaper,
    RemoveFromFavorites,
    HideCurrentWallpaper,
    ListHidden,
    NextWallpaper,
    PreviousWallpaper,
    ShowImageAgain,
    RepairAgent,
    SaveRotation,
    ChooseTextFile,
    SaveWallpaperText,
    SetShowInTray,
    StartAgent,
} from '../../wailsjs/go/main/App';
import {main} from '../../wailsjs/go/models';
import {BackendError, describeError, toBackendError} from '../lib/backend';
import {collectionCount} from '../lib/collections';
import {
    clockSizes,
    clockTime,
    corners,
    effectLevels,
    intervalLabel,
    parseSourceKey,
    relativeTime,
    seasonDates,
    shortDate,
    sourceKey,
    styleMixes,
    styleSize,
    styles,
    tones,
} from '../lib/rotation';
import {useI18n} from './LanguageProvider';

const refreshInterval = 30_000;

interface Props {
    // The view refreshes while it is visible.
    active: boolean;
}

// WallpaperView sets up automatic wallpaper rotation. Every change is
// applied at once; the background agent picks it up.
export function WallpaperView({active}: Props) {
    const {t, rich, lang} = useI18n();
    const [state, setState] = useState<main.RotationState | null>(null);
    const [collections, setCollections] = useState<main.CollectionInfo[]>([]);
    const [savedSearches, setSavedSearches] = useState<main.SavedSearch[]>([]);
    const [folders, setFolders] = useState<main.FolderInfo[]>([]);
    const [busy, setBusy] = useState<'save' | 'next' | 'previous' | 'hide' | 'favorite' | null>(null);
    // Images kept out of rotation ("Don't show again").
    const [hidden, setHidden] = useState<main.LibraryItem[]>([]);
    const [error, setError] = useState<BackendError | null>(null);
    const [, setTick] = useState(0); // re-renders relative times
    // The season of the old Japanese calendar (ADR 0060).
    const [season, setSeason] = useState<main.SeasonInfo | null>(null);

    const refresh = useCallback(() => {
        GetRotation()
            .then(setState)
            .catch((err: unknown) => setError(toBackendError(err)));
        GetSeason()
            .then(setSeason)
            .catch(() => {}); // the tab works without it
    }, []);

    // The season's name is in the window's language.
    useEffect(() => {
        if (active) refresh();
    }, [lang]);

    useEffect(() => {
        if (!active) return;
        refresh();
        ListCollections()
            .then(setCollections)
            .catch(() => {}); // the whole library is still offered
        ListSavedSearches()
            .then(setSavedSearches)
            .catch(() => {});
        ListFolders()
            .then(setFolders)
            .catch(() => {});
        ListHidden()
            .then(setHidden)
            .catch(() => {});
        const timer = window.setInterval(() => {
            refresh();
            setTick((n) => n + 1);
        }, refreshInterval);
        return () => window.clearInterval(timer);
    }, [active, refresh]);

    function apply(action: () => Promise<main.RotationState>, kind: 'save' | 'next' | 'previous' | 'hide' | 'favorite') {
        setBusy(kind);
        setError(null);
        action()
            .then(setState)
            .catch((err: unknown) => {
                setError(toBackendError(err));
                refresh(); // show what is actually in effect
            })
            .finally(() => setBusy(null));
    }

    function save(change: Partial<main.RotationSettings>) {
        if (!state) return;
        const next = new main.RotationSettings({...state.settings, ...change});
        apply(() => SaveRotation(next), 'save');
    }

    function saveText(change: Partial<main.WallpaperText>) {
        if (!state) return;
        const next = new main.WallpaperText({...state.text, ...change});
        apply(() => SaveWallpaperText(next), 'save');
    }

    // chooseTextFile asks for the file and turns the text on with it.
    function chooseTextFile() {
        ChooseTextFile()
            .then((path) => {
                if (path) saveText({textFilePath: path, textFile: true});
            })
            .catch((err: unknown) => setError(toBackendError(err)));
    }

    if (!state) {
        return (
            <section className="wallpaper">
                <h2>{t('tabs.wallpaper')}</h2>
                {error ? <p className="error">{describeError(t, error)}</p> : <p className="muted">{t('search.loading')}</p>}
            </section>
        );
    }

    const s = state.settings;
    const collectionMissing = s.collectionId !== 0 && !collections.some((c) => c.id === s.collectionId);
    const searchMissing = s.savedSearchId !== 0 && !savedSearches.some((x) => x.id === s.savedSearchId);
    const folderMissing = s.folderId !== 0 && !folders.some((f) => f.id === s.folderId);
    const fromSearch = s.season || (s.savedSearchId !== 0 && !searchMissing);
    // A saved search downloads images when it has none, so it can always try.
    const nothingToShow = state.sourceImages === 0 && !fromSearch;

    return (
        <section className="wallpaper" aria-busy={busy !== null}>
            <h2>{t('tabs.wallpaper')}</h2>

            {season && (
                <div className="season-card" title={t('season.help')}>
                    <p className="season-name">
                        <span lang="ja">{season.kanji}</span> {season.name}
                    </p>
                    <p className="muted small">
                        {t('season.dates', {
                            dates: seasonDates(lang, season.from, season.until),
                            index: season.index,
                            count: season.seasonsLen,
                        })}{' '}
                        ·{' '}
                        {t('season.next', {
                            date: shortDate(lang, season.nextFrom),
                            kanji: season.nextKanji,
                            name: season.nextName,
                        })}
                    </p>
                </div>
            )}

            {error && (
                <p className="error" role="alert">
                    {describeError(t, error)}
                </p>
            )}

            <div className="wallpaper-now">
                <button
                    type="button"
                    className="btn secondary"
                    onClick={() => apply(PreviousWallpaper, 'previous')}
                    disabled={busy !== null || !state.lastChange}
                    title={t('wallpaper.previousHelp')}
                >
                    {busy === 'previous' ? t('wallpaper.changing') : t('wallpaper.previous')}
                </button>
                <button
                    type="button"
                    className="btn"
                    onClick={() => apply(NextWallpaper, 'next')}
                    disabled={busy !== null || nothingToShow}
                    aria-describedby="wallpaper-now-note"
                >
                    {busy === 'next' ? t('wallpaper.changing') : t('wallpaper.next')}
                </button>
                <button
                    type="button"
                    className={state.currentFavorite ? 'btn secondary favorite on' : 'btn secondary favorite'}
                    onClick={() =>
                        apply(
                            state.currentFavorite
                                ? () => RemoveFromFavorites(state.lastImageId).then(() => GetRotation())
                                : FavoriteCurrentWallpaper,
                            'favorite',
                        )
                    }
                    disabled={busy !== null || !state.lastChange}
                    aria-pressed={state.currentFavorite}
                    title={
                        state.currentFavorite
                            ? t('wallpaper.favoriteOnHelp')
                            : t('wallpaper.favoriteOffHelp')
                    }
                >
                    <span aria-hidden="true">{state.currentFavorite ? '♥' : '♡'}</span>{' '}
                    {state.currentFavorite ? t('library.inFavorites') : t('library.addFavorite')}
                </button>
                <button
                    type="button"
                    className="btn secondary"
                    onClick={() =>
                        apply(async () => {
                            const next = await HideCurrentWallpaper();
                            // The list below gains the image.
                            ListHidden()
                                .then(setHidden)
                                .catch(() => {});
                            return next;
                        }, 'hide')
                    }
                    disabled={busy !== null || !state.lastChange}
                    title={t('wallpaper.hideHelp')}
                >
                    {busy === 'hide' ? t('wallpaper.changing') : t('wallpaper.hide')}
                </button>
                <p className="muted" id="wallpaper-now-note">
                    {nothingToShow
                        ? s.collectionId !== 0 && !collectionMissing
                            ? t('wallpaper.collectionEmpty')
                            : t('wallpaper.noImages')
                        : state.lastChange
                          ? t('wallpaper.lastChanged', {when: relativeTime(t, state.lastChange)})
                          : t('wallpaper.neverChanged')}
                </p>
            </div>

            <fieldset className="rotation" disabled={busy === 'save'}>
                <legend>{t('wallpaper.rotation')}</legend>

                <label className="toggle">
                    <input type="checkbox" checked={s.enabled} onChange={(e) => save({enabled: e.target.checked})}/>
                    <span>{t('wallpaper.rotate')}</span>
                </label>

                <label>
                    {t('wallpaper.howOften')}
                    <select value={s.interval} onChange={(e) => save({interval: e.target.value})}>
                        {state.intervals.map((i) => (
                            <option key={i} value={i}>
                                {intervalLabel(t, i)}
                            </option>
                        ))}
                    </select>
                </label>

                <label>
                    {t('wallpaper.imagesFrom')}
                    <select
                        value={sourceKey(s)}
                        onChange={(e) => save(parseSourceKey(e.target.value))}
                    >
                        <optgroup label={t('season.group')}>
                            <option value="season">{t('season.source')}</option>
                        </optgroup>
                        <optgroup label={t('wallpaper.yourLibrary')}>
                            <option value="library">{t('wallpaper.wholeLibrary')}</option>
                            {collections.map((c) => (
                                <option key={c.id} value={sourceKey({collectionId: c.id})}>
                                    {c.name} ({collectionCount(t, c.images)})
                                </option>
                            ))}
                            {collectionMissing && (
                                <option value={sourceKey(s)}>{t('wallpaper.deletedCollection')}</option>
                            )}
                        </optgroup>
                        <optgroup label={t('wallpaper.fromSearch')}>
                            {savedSearches.map((x) => (
                                <option key={x.id} value={sourceKey({savedSearchId: x.id})}>
                                    {x.name}
                                </option>
                            ))}
                            {searchMissing && (
                                <option value={sourceKey(s)}>{t('wallpaper.deletedSearch')}</option>
                            )}
                            {savedSearches.length === 0 && !searchMissing && (
                                <option disabled value="none">{t('wallpaper.noSearches')}</option>
                            )}
                        </optgroup>
                        <optgroup label={t('wallpaper.yourFolders')}>
                            {folders.map((f) => (
                                <option key={f.id} value={sourceKey({folderId: f.id})}>
                                    {f.name} ({collectionCount(t, f.images)})
                                </option>
                            ))}
                            {folderMissing && (
                                <option value={sourceKey(s)}>{t('wallpaper.removedFolder')}</option>
                            )}
                            {folders.length === 0 && !folderMissing && (
                                <option disabled value="no-folder">{t('wallpaper.noFolders')}</option>
                            )}
                        </optgroup>
                    </select>
                </label>
                <p className="muted small">
                    {s.season
                        ? t('season.sourceHelp', {
                              images: collectionCount(t, state.sourceImages),
                              search: season?.search ?? '',
                          })
                        : fromSearch
                        ? t('wallpaper.sourceSearch', {images: collectionCount(t, state.sourceImages)})
                        : s.folderId !== 0 && !folderMissing
                          ? t('wallpaper.sourceFolder', {images: collectionCount(t, state.sourceImages)})
                          : t('wallpaper.source', {images: collectionCount(t, state.sourceImages)})}
                </p>

                <div role="radiogroup" aria-label={t('wallpaper.order')} className="order">
                    <label className="toggle">
                        <input
                            type="radio"
                            name="order"
                            checked={s.order === 'random'}
                            onChange={() => save({order: 'random'})}
                        />
                        <span>{t('wallpaper.orderRandom')}</span>
                    </label>
                    <label className="toggle">
                        <input
                            type="radio"
                            name="order"
                            checked={s.order === 'sequential'}
                            onChange={() => save({order: 'sequential'})}
                        />
                        <span>{t('wallpaper.orderAdded')}</span>
                    </label>
                </div>
            </fieldset>

            <div className="rotation-status" aria-live="polite">
                {s.enabled && state.agent.running && state.nextChange && (
                    <p>
                        {t('wallpaper.nextChange', {
                            time: clockTime(state.nextChange, lang),
                            when: relativeTime(t, state.nextChange),
                        })}
                    </p>
                )}
                {(s.enabled || state.text.clock || state.showInTray) && !state.agent.running && !state.agent.error && (
                    <div className="warning" role="alert">
                        <p>
                            {s.enabled
                                ? t('wallpaper.agentDownRotation')
                                : state.text.clock
                                  ? t('wallpaper.agentDownClock')
                                  : t('wallpaper.agentDownTray')}
                        </p>
                        <button
                            type="button"
                            className="btn secondary"
                            onClick={() => apply(StartAgent, 'save')}
                            disabled={busy !== null}
                        >
                            {t('wallpaper.startAgent')}
                        </button>
                    </div>
                )}
                {state.agent.error && <p className="error">{state.agent.error}</p>}
                {!s.enabled && <p className="muted">{t('wallpaper.rotationOff')}</p>}
                <p className="muted small">
                    {t('wallpaper.agentHelp')}
                </p>
            </div>

            <fieldset className="wallpaper-text" disabled={busy === 'save'}>
                <legend>{t('wallpaper.onWallpaper')}</legend>
                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.credit}
                        onChange={(e) => saveText({credit: e.target.checked})}
                    />
                    <span>{t('wallpaper.showCredit')}</span>
                </label>
                <label>
                    {t('wallpaper.corner')}
                    <select
                        value={state.text.creditCorner}
                        onChange={(e) => saveText({creditCorner: e.target.value})}
                        disabled={!state.text.credit}
                    >
                        {corners(t).map((c) => (
                            <option key={c.value} value={c.value}>
                                {c.label}
                            </option>
                        ))}
                    </select>
                </label>

                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.clock}
                        onChange={(e) => saveText({clock: e.target.checked})}
                    />
                    <span>{t('wallpaper.showClock')}</span>
                </label>
                <div className="clock-options">
                    <label>
                        {t('wallpaper.corner')}
                        <select
                            value={state.text.clockCorner}
                            onChange={(e) => saveText({clockCorner: e.target.value})}
                            disabled={!state.text.clock}
                        >
                            {corners(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.time')}
                        <select
                            value={state.text.clock12h ? '12h' : '24h'}
                            onChange={(e) => saveText({clock12h: e.target.value === '12h'})}
                            disabled={!state.text.clock}
                        >
                            <option value="24h">{t('wallpaper.time24')}</option>
                            <option value="12h">{t('wallpaper.time12')}</option>
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.size')}
                        <select
                            value={state.text.clockSize}
                            onChange={(e) => saveText({clockSize: e.target.value})}
                            disabled={!state.text.clock}
                        >
                            {clockSizes(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>
                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.clockDate}
                        onChange={(e) => saveText({clockDate: e.target.checked})}
                        disabled={!state.text.clock}
                    />
                    <span>{t('wallpaper.showDate')}</span>
                </label>

                <p className="muted small">
                    {t('wallpaper.clockHelp')}
                </p>

                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.season}
                        onChange={(e) => saveText({season: e.target.checked})}
                    />
                    <span>{t('season.show')}</span>
                </label>
                <div className="clock-options">
                    <label>
                        {t('wallpaper.corner')}
                        <select
                            value={state.text.seasonCorner}
                            onChange={(e) => saveText({seasonCorner: e.target.value})}
                            disabled={!state.text.season}
                        >
                            {corners(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.size')}
                        <select
                            value={state.text.seasonSize}
                            onChange={(e) => saveText({seasonSize: e.target.value})}
                            disabled={!state.text.season}
                        >
                            {clockSizes(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>
                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.seasonKanji}
                        onChange={(e) => saveText({seasonKanji: e.target.checked})}
                        disabled={!state.text.season}
                    />
                    <span>{t('season.kanji')}</span>
                </label>

                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.textFile}
                        disabled={!state.text.textFilePath}
                        onChange={(e) => saveText({textFile: e.target.checked})}
                    />
                    <span>{t('wallpaper.showText')}</span>
                </label>
                <div className="clock-options">
                    <p className="text-file-path">
                        {state.text.textFilePath ? <code>{state.text.textFilePath}</code> : t('wallpaper.noFile')}{' '}
                        <button type="button" className="btn secondary" onClick={chooseTextFile}>
                            {t('wallpaper.chooseFile')}
                        </button>
                    </p>
                    <label>
                        {t('wallpaper.corner')}
                        <select
                            value={state.text.textFileCorner}
                            onChange={(e) => saveText({textFileCorner: e.target.value})}
                            disabled={!state.text.textFile}
                        >
                            {corners(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.size')}
                        <select
                            value={state.text.textFileSize}
                            onChange={(e) => saveText({textFileSize: e.target.value})}
                            disabled={!state.text.textFile}
                        >
                            {clockSizes(t).map((c) => (
                                <option key={c.value} value={c.value}>
                                    {c.label}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>
                <p className="muted small">
                    {rich('wallpaper.textHelp', {command: <code>df -h</code>})}
                </p>

                <h3 className="wallpaper-text-heading">{t('wallpaper.effects')}</h3>
                <div className="clock-options">
                    <label>
                        {t('wallpaper.style')}
                        <select value={state.text.style} onChange={(e) => saveText({style: e.target.value})}>
                            {styles(t).map((s) => (
                                <option key={s.value} value={s.value}>
                                    {s.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    {state.text.style !== 'none' && (
                        <>
                            <label>
                                {styleSize(t, state.text.style).label}
                                <select
                                    value={state.text.styleSize}
                                    onChange={(e) => saveText({styleSize: e.target.value})}
                                >
                                    {styleSize(t, state.text.style).options.map((o) => (
                                        <option key={o.value} value={o.value}>
                                            {o.label}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            <label>
                                {t('wallpaper.strength')}
                                <select
                                    value={state.text.styleMix}
                                    onChange={(e) => saveText({styleMix: Number(e.target.value)})}
                                >
                                    {styleMixes.map((m) => (
                                        <option key={m.value} value={m.value}>
                                            {m.label}
                                        </option>
                                    ))}
                                </select>
                            </label>
                        </>
                    )}
                </div>
                <div className="clock-options">
                    <label>
                        {t('wallpaper.darken')}
                        <select value={state.text.darken} onChange={(e) => saveText({darken: e.target.value})}>
                            {effectLevels(t).map((l) => (
                                <option key={l.value} value={l.value}>
                                    {l.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.blur')}
                        <select value={state.text.blur} onChange={(e) => saveText({blur: e.target.value})}>
                            {effectLevels(t).map((l) => (
                                <option key={l.value} value={l.value}>
                                    {l.label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <label>
                        {t('wallpaper.colors')}
                        <select value={state.text.tone} onChange={(e) => saveText({tone: e.target.value})}>
                            {tones(t).map((tone) => (
                                <option key={tone.value} value={tone.value}>
                                    {tone.label}
                                </option>
                            ))}
                        </select>
                    </label>
                </div>
                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.text.vignette}
                        onChange={(e) => saveText({vignette: e.target.checked})}
                    />
                    <span>{t('wallpaper.vignette')}</span>
                </label>
                <p className="muted small">
                    {t('wallpaper.effectsHelp')}
                </p>

                <p className="muted small">
                    {t('wallpaper.copyHelp')}
                    {state.varietyRunning && ` ${t('wallpaper.varietyText')}`}
                </p>
            </fieldset>

            <fieldset className="hidden-images">
                <legend>{t('wallpaper.hidden')}</legend>
                {hidden.length === 0 ? (
                    <p className="muted small">
                        {t('wallpaper.noHidden')}
                    </p>
                ) : (
                    <ul className="hidden-list">
                        {hidden.map((item) => (
                            <li key={item.id}>
                                <img src={item.image.thumbnailUrl} alt="" loading="lazy" />
                                <button
                                    type="button"
                                    className="btn secondary"
                                    onClick={() =>
                                        ShowImageAgain(item.id)
                                            .then(() => setHidden((list) => list.filter((x) => x.id !== item.id)))
                                            .catch((err: unknown) => setError(toBackendError(err)))
                                    }
                                >
                                    {t('wallpaper.showAgain')}
                                </button>
                            </li>
                        ))}
                    </ul>
                )}
            </fieldset>

            <fieldset className="tray" disabled={busy === 'save'}>
                <legend>{t('wallpaper.tray')}</legend>
                <label className="toggle">
                    <input
                        type="checkbox"
                        checked={state.showInTray}
                        onChange={(e) => {
                            const show = e.target.checked;
                            apply(() => SetShowInTray(show), 'save');
                        }}
                    />
                    <span>{t('wallpaper.showTray')}</span>
                </label>
                <p className="muted small">
                    {t('wallpaper.trayHelp')}
                </p>
                {state.showInTray && !state.trayHost && (
                    <p className="warning" role="note">
                        {t('wallpaper.noTrayHost')}
                    </p>
                )}
            </fieldset>

            {state.agent.outdated && (
                <div className="warning" role="alert">
                    <p>
                        {t('wallpaper.agentOutdated')}
                    </p>
                    <button
                        type="button"
                        className="btn secondary"
                        onClick={() => apply(RepairAgent, 'save')}
                        disabled={busy !== null}
                    >
                        {t('wallpaper.useThisCopy')}
                    </button>
                </div>
            )}

            {state.varietyRunning && (
                <div className="warning" role="note">
                    <p>
                        {t('wallpaper.varietyRunning')}
                    </p>
                </div>
            )}
        </section>
    );
}
