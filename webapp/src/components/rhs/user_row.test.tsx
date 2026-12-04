import fs from 'fs';
import path from 'path';

import React from 'react';
import {renderToStaticMarkup} from 'react-dom/server';
import {IntlProvider} from 'react-intl';

import UserRow from './user_row';

const users: Record<string, {id: string; username: string}> = {
    owner: {id: 'owner', username: 'owner'},
};

jest.mock('react-redux', () => ({
    useSelector: (selector: (state: unknown) => unknown) => selector({}),
}));
jest.mock('mattermost-redux/selectors/entities/users', () => ({
    getUser: (_state: unknown, id: string) => users[id],
}));

// Jest maps i18n JSON imports to a mock, so read the real catalog from disk.
function messages(locale: string): Record<string, string> {
    return JSON.parse(fs.readFileSync(path.join(__dirname, '../../../i18n', `${locale}.json`), 'utf8'));
}

function renderRow(locale: string) {
    return renderToStaticMarkup(
        <IntlProvider
            locale={locale}
            messages={messages(locale)}
        >
            <UserRow
                ownership={{user: 'owner', granted_by: 'missing', badge: 1, time: '2026-12-04T00:00:00Z', reason: ''} as never}
                onClick={jest.fn()}
            />
        </IntlProvider>,
    );
}

describe('UserRow', () => {
    test('shows an unknown granter in English', () => {
        expect(renderRow('en')).toContain('Granted by: unknown');
    });

    test('shows an unknown granter in Korean', () => {
        const html = renderRow('ko');
        expect(html).toContain('부여자: 알 수 없음');
        expect(html).not.toContain('unknown');
    });
});
