import React from 'react'
import {createRoot} from 'react-dom/client'
import './style.css'
import App from './App'
import {ErrorBoundary} from './components/ErrorBoundary'
import {LanguageProvider} from './components/LanguageProvider'

const container = document.getElementById('root')

const root = createRoot(container!)

root.render(
    <React.StrictMode>
        <ErrorBoundary>
            <LanguageProvider>
                <App/>
            </LanguageProvider>
        </ErrorBoundary>
    </React.StrictMode>
)
