import fs from 'fs';
import path from 'path';

import {recordState} from 'a11y/sweep';
import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {IntlProvider} from 'react-intl';

// Jest maps i18n JSON imports to a mock, so read the real catalog from disk.
export function messages(locale: string): Record<string, string> {
    return JSON.parse(fs.readFileSync(path.join(__dirname, '../../../i18n', `${locale}.json`), 'utf8'));
}

export function render(node: React.ReactElement, locale = 'ko'): string {
    const html = renderMarkup(node, locale);

    // What a test draws goes to the accessibility sweep.
    const holder = document.createElement('div');
    holder.innerHTML = html;
    recordState(holder);
    return html;
}

function renderMarkup(node: React.ReactElement, locale: string): string {
    return renderToStaticMarkup(
        <IntlProvider
            locale={locale}
            messages={messages(locale)}
            onError={(err) => {
                throw err;
            }}
        >
            {node}
        </IntlProvider>,
    );
}
