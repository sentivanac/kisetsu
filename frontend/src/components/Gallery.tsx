import {images} from '../../wailsjs/go/models';
import {imageKey, orientationOf} from '../lib/images';
import {useI18n} from './LanguageProvider';

interface Props {
    items: images.Image[];
    sourceName: (providerId: string) => string;
    // Keys of images already in the library.
    inLibrary?: (key: string) => boolean;
    // Download progress from 0 to 100, null when unknown, undefined when
    // the image is not being downloaded.
    downloadPercent?: (key: string) => number | null | undefined;
    onSelect: (index: number) => void;
}

// Gallery shows search results as a responsive grid of thumbnails.
// Thumbnails load lazily, so only visible rows are downloaded.
export function Gallery({items, sourceName, inLibrary, downloadPercent, onSelect}: Props) {
    const {t, lang} = useI18n();
    const shapeName = (shape: 'portrait' | 'square') => t(shape === 'portrait' ? 'shape.portrait' : 'shape.square');
    return (
        <ul className="gallery">
            {items.map((img, index) => {
                const key = imageKey(img);
                const saved = inLibrary?.(key) ?? false;
                const pct = downloadPercent?.(key);
                // Thumbnails are cropped to 3:2, so the shape is marked.
                const shape = orientationOf(img.width, img.height);
                return (
                <li key={key}>
                    <button
                        type="button"
                        className="gallery-item"
                        onClick={() => onSelect(index)}
                        aria-label={[
                            t('gallery.openPreview'),
                            shape === 'portrait' || shape === 'square' ? shapeName(shape).toLocaleLowerCase(lang) : '',
                            t('gallery.size', {width: img.width, height: img.height}),
                            t('gallery.from', {source: sourceName(img.provider)}),
                            saved ? t('gallery.inLibrary') : '',
                        ]
                            .filter(Boolean)
                            .join(', ')}
                    >
                        <img
                            src={img.thumbnailUrl}
                            alt=""
                            loading="lazy"
                            decoding="async"
                            width={300}
                            height={200}
                        />
                        {shape === 'portrait' && (
                            <span className="gallery-badge gallery-shape" title={shapeName('portrait')}>
                                ▯<span className="sr-only">{shapeName('portrait')}</span>
                            </span>
                        )}
                        {shape === 'square' && (
                            <span className="gallery-badge gallery-shape" title={shapeName('square')}>
                                □<span className="sr-only">{shapeName('square')}</span>
                            </span>
                        )}
                        <span className="gallery-badge gallery-source">{sourceName(img.provider)}</span>
                        {saved && (
                            <span className="gallery-badge gallery-saved" title={t('download.inLibrary')}>
                                ✓<span className="sr-only">{t('download.inLibrary')}</span>
                            </span>
                        )}
                        <span className="gallery-badge">
                            {img.width} × {img.height}
                        </span>
                        {pct !== undefined && (
                            <progress className="gallery-progress" max={100} value={pct ?? undefined}/>
                        )}
                    </button>
                </li>
                );
            })}
        </ul>
    );
}
