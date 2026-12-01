import {useEffect, useRef, useState} from 'react';
import {GetAbout, GetThirdPartyLicenses, SetUpdateCheck} from '../../wailsjs/go/main/App';
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {main} from '../../wailsjs/go/models';
import {useUpdate} from '../lib/useUpdate';
import {languageNames} from '../lib/i18n';
import {useI18n} from './LanguageProvider';
import icon from '../assets/icon.png';

interface Props {
    onClose: () => void;
}

// AboutDialog shows the version, the author, the license and the credits:
// where images come from, and the third-party code built into Kisetsu.
export function AboutDialog({onClose}: Props) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [about, setAbout] = useState<main.About | null>(null);
    // The third-party licenses, read when asked for: about 160 KB.
    const [licenses, setLicenses] = useState<string | null>(null);
    const [licensesError, setLicensesError] = useState(false);
    const update = useUpdate();
    const [updateError, setUpdateError] = useState(false);
    const {t, rich, state: language, setLanguage} = useI18n();
    const [languageError, setLanguageError] = useState(false);

    function chooseLanguage(choice: string) {
        setLanguageError(false);
        setLanguage(choice).catch(() => setLanguageError(true));
    }

    // The result arrives through useUpdate.
    function setUpdateCheck(on: boolean) {
        setUpdateError(false);
        SetUpdateCheck(on).catch(() => setUpdateError(true));
    }

    function showLicenses() {
        setLicensesError(false);
        GetThirdPartyLicenses()
            .then(setLicenses)
            .catch(() => setLicensesError(true));
    }

    useEffect(() => {
        const el = dialog.current;
        if (el && !el.open) el.showModal();
        GetAbout()
            .then(setAbout)
            .catch(() => {}); // the dialog still shows the credits
    }, []);

    const link = (url: string, label: string) => (
        <button type="button" className="link" onClick={() => BrowserOpenURL(url)}>
            {label}
        </button>
    );

    return (
        <dialog ref={dialog} className="about" onClose={onClose} aria-labelledby="about-title">
            {/* Only the body scrolls, so Close stays visible in a low window. */}
            <div className="about-body">
                <div className="about-columns">
                    <section className="about-app">
                        <img className="about-icon" src={icon} alt="" />
                        <h2 id="about-title">
                            Kisetsu <span lang="ja">季節</span>
                        </h2>
                        {about && <p className="muted">{t('about.version', {version: about.version})}</p>}
                        <p>{t('about.tagline')}</p>
                        {about && (
                            <>
                                <p>
                                    © 2026 {link(about.authorUrl, about.author)}
                                    <br />
                                    {link(about.licenseUrl, t('about.license', {license: about.license}))}
                                </p>
                                <p>
                                    {link(about.projectUrl, t('about.website'))} ·{' '}
                                    {link(about.issuesUrl, t('about.reportProblem'))}
                                </p>
                            </>
                        )}
                        {update && (
                            <div className="about-update">
                                {update.available && (
                                    <p>{link(update.url, t('about.updateAvailable', {version: update.available}))}</p>
                                )}
                                {update.available && update.viaSystem && (
                                    <p className="muted small">
                                        {rich('about.viaSystem', {command: <code>sudo apt upgrade</code>})}
                                    </p>
                                )}
                                <label>
                                    <input
                                        type="checkbox"
                                        checked={update.enabled}
                                        onChange={(e) => setUpdateCheck(e.target.checked)}
                                    />
                                    {t('about.checkUpdates')}
                                </label>
                                <p className="muted small">
                                    {t('about.checkUpdatesHelp')}
                                </p>
                                {updateError && <p className="error small">{t('common.settingNotSaved')}</p>}
                            </div>
                        )}
                        <div className="about-language">
                            <label>
                                {t('about.language')}
                                <select value={language.choice} onChange={(e) => chooseLanguage(e.target.value)}>
                                    <option value="">
                                        {t('about.languageSystem', {
                                            language: languageNames[language.system || 'en'],
                                        })}
                                    </option>
                                    {language.supported.map((l) => (
                                        <option key={l} value={l} lang={l}>
                                            {languageNames[l] ?? l}
                                        </option>
                                    ))}
                                </select>
                            </label>
                            {languageError && <p className="error small">{t('common.settingNotSaved')}</p>}
                        </div>
                    </section>

                    <section className="about-credits" aria-labelledby="about-credits">
                        <h3 id="about-credits">{t('about.credits')}</h3>
                        <ul>
                            <li>{t('about.creditsImages')}</li>
                            <li>{t('about.creditsFonts')}</li>
                            <li>{t('about.creditsBuiltWith')}</li>
                        </ul>
                        {about?.hasThirdPartyLicenses && licenses === null && (
                            <button type="button" className="btn secondary" onClick={showLicenses}>
                                {t('about.thirdPartyLicenses')}
                            </button>
                        )}
                        {licensesError && <p className="error small">{t('about.licensesNotRead')}</p>}
                    </section>
                </div>

                {licenses !== null && (
                    <pre className="about-licenses" tabIndex={0} aria-label={t('about.thirdPartyLicenses')}>
                        {licenses}
                    </pre>
                )}
            </div>

            <form method="dialog" className="about-footer">
                <span className="muted small">{about && `${about.platform} · ${about.goVersion}`}</span>
                <button type="submit" className="btn" autoFocus>
                    {t('common.close')}
                </button>
            </form>
        </dialog>
    );
}
