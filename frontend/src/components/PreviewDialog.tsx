import {KeyboardEvent, ReactNode, useEffect, useRef, useState} from 'react';
import {BrowserOpenURL} from '../../wailsjs/runtime/runtime';
import {images} from '../../wailsjs/go/models';
import {formatFileSize, formatType, licenseLabel} from '../lib/images';
import {useI18n} from './LanguageProvider';

interface Props {
    image: images.Image;
    providerName: string;
    // The full image to show; defaults to the provider's download URL.
    // The library passes its local file instead.
    fullUrl?: string;
    // Rendered under the details, e.g. a download button.
    actions?: ReactNode;
    onClose: () => void;
    onPrevious?: () => void;
    onNext?: () => void;
}

// PreviewDialog shows one image large, with its details and attribution.
// The uncropped thumbnail appears immediately; the full image replaces it
// once downloaded. The full file is only fetched when a preview is opened.
export function PreviewDialog({image, fullUrl, providerName, actions, onClose, onPrevious, onNext}: Props) {
    const {t, lang, goText} = useI18n();
    const full = fullUrl || image.downloadUrl;
    const dialog = useRef<HTMLDialogElement>(null);
    // Status is derived from which URL finished loading, so switching images
    // cannot leave a stale "loaded" or "loading" state behind.
    const [result, setResult] = useState<{url: string; ok: boolean} | null>(null);
    const status = result?.url !== full ? 'loading' : result.ok ? 'loaded' : 'failed';
    // The blurred placeholder is removed once the full image has faded in,
    // so it can never show through again.
    const [fadedUrl, setFadedUrl] = useState<string | null>(null);
    const showPlaceholder = fadedUrl !== full;

    useEffect(() => {
        const el = dialog.current;
        if (el && !el.open) el.showModal();
    }, []);

    useEffect(() => {
        if (status !== 'loaded') return;
        const url = full;
        // Slightly longer than the CSS fade (0.3 s).
        const timer = window.setTimeout(() => setFadedUrl(url), 350);
        return () => window.clearTimeout(timer);
    }, [status, full]);

    function onKeyDown(event: KeyboardEvent) {
        if (event.key === 'ArrowLeft' && onPrevious) {
            event.preventDefault();
            onPrevious();
        } else if (event.key === 'ArrowRight' && onNext) {
            event.preventDefault();
            onNext();
        }
    }

    const size = formatFileSize(image.fileSize, lang);
    const type = formatType(image.mimeType);

    return (
        <dialog ref={dialog} className="preview" onClose={onClose} onKeyDown={onKeyDown} aria-label={t('preview.title')}>
            <div className="preview-image">
                {showPlaceholder && (
                    <img
                        key={image.previewUrl}
                        className="preview-placeholder"
                        src={image.previewUrl || image.thumbnailUrl}
                        alt=""
                        aria-hidden="true"
                    />
                )}
                <img
                    key={full}
                    className={status === 'loaded' ? 'preview-full loaded' : 'preview-full'}
                    src={full}
                    alt={t('preview.alt', {source: providerName, width: image.width, height: image.height})}
                    onLoad={() => setResult({url: full, ok: true})}
                    onError={() => setResult({url: full, ok: false})}
                />
                {status === 'loading' && <p className="preview-status">{t('preview.loading')}</p>}
                {status === 'failed' && <p className="preview-status error">{t('preview.failed')}</p>}
            </div>

            <aside className="preview-details">
                <dl className="info">
                    <dt>{t('preview.size')}</dt>
                    <dd>
                        {image.width} × {image.height}
                    </dd>
                    {(type || size) && (
                        <>
                            <dt>{t('preview.file')}</dt>
                            <dd>{[type, size].filter(Boolean).join(' · ')}</dd>
                        </>
                    )}
                    <dt>{t('preview.source')}</dt>
                    <dd>{providerName}</dd>
                    <dt>{t('preview.author')}</dt>
                    <dd>
                        {image.author.name ? (
                            image.author.url ? (
                                <button type="button" className="link" onClick={() => BrowserOpenURL(image.author.url)}>
                                    {image.author.name}
                                </button>
                            ) : (
                                image.author.name
                            )
                        ) : image.author.credit ? (
                            t('preview.seeNote')
                        ) : (
                            t('preview.unknown')
                        )}
                    </dd>
                    <dt>{t('preview.license')}</dt>
                    <dd>
                        {image.license.url ? (
                            <button type="button" className="link" onClick={() => BrowserOpenURL(image.license.url)}>
                                {licenseLabel(t, image.license)}
                            </button>
                        ) : (
                            licenseLabel(t, image.license)
                        )}
                    </dd>
                </dl>
                {image.author.credit && (
                    // Kept in full: it often holds the author's conditions of use.
                    <details className="credit">
                        <summary>{t('preview.note')}</summary>
                        <p>{image.author.credit}</p>
                    </details>
                )}
                {image.license.notice && <p className="notice">{goText(image.license.notice)}</p>}

                {actions}

                <div className="preview-actions">
                    {/* Images from the user's own folders have no page. */}
                    {image.pageUrl && (
                        <button type="button" className="btn secondary" onClick={() => BrowserOpenURL(image.pageUrl)}>
                            {t('preview.openOn', {source: providerName})}
                        </button>
                    )}
                    {image.sourceUrl && (
                        <button type="button" className="btn secondary" onClick={() => BrowserOpenURL(image.sourceUrl)}>
                            {t('preview.originalSource')}
                        </button>
                    )}
                </div>

                <div className="preview-nav">
                    <button type="button" className="btn secondary" onClick={onPrevious} disabled={!onPrevious}>
                        ← {t('preview.previous')}
                    </button>
                    <button type="button" className="btn secondary" onClick={onNext} disabled={!onNext}>
                        {t('preview.next')} →
                    </button>
                    <button type="button" className="btn secondary" onClick={() => dialog.current?.close()}>
                        {t('common.close')}
                    </button>
                </div>
            </aside>
        </dialog>
    );
}
