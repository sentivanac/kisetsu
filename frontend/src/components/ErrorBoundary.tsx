import {Component, ErrorInfo, ReactNode} from 'react';
import {translator} from '../lib/locales';

interface Props {
    children: ReactNode;
}

interface State {
    failed: boolean;
}

// Keeps a rendering error from leaving the window blank.
// React only supports error boundaries as class components.
export class ErrorBoundary extends Component<Props, State> {
    state: State = {failed: false};

    static getDerivedStateFromError(): State {
        return {failed: true};
    }

    componentDidCatch(error: Error, info: ErrorInfo) {
        console.error('UI error', error, info.componentStack);
    }

    render() {
        if (this.state.failed) {
            // The boundary is outside LanguageProvider, which sets the
            // page's language.
            const t = translator(document.documentElement.lang);
            return (
                <main className="app" role="alert">
                    <h1 className="title">{t('crash.title')}</h1>
                    <p className="tagline">{t('crash.text')}</p>
                    <button type="button" className="btn" onClick={() => window.location.reload()}>
                        {t('crash.reload')}
                    </button>
                </main>
            );
        }
        return this.props.children;
    }
}
