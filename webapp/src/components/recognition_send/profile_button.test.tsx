import React, {act} from 'react';
import {createRoot} from 'react-dom/client';
import {IntlProvider} from 'react-intl';

import type {UserProfile} from '@mattermost/types/users';

import {ProfileButton} from './profile_button';

import {messages, render} from '../recognition_admin/test_utils';

const me = {id: 'me', username: 'me', roles: 'system_user'} as UserProfile;
const minji = {id: 'minji', username: 'minji', nickname: '민지', roles: 'system_user'} as UserProfile;

function button(props: Partial<React.ComponentProps<typeof ProfileButton>> = {}) {
    return (
        <ProfileButton
            user={minji}
            currentUser={me}
            hide={jest.fn()}
            run={jest.fn()}
            {...props}
        />
    );
}

describe('profile popover: recognize', () => {
    test('draws nothing for yourself, bots, guests, or when you are a guest', () => {
        expect(render(button({user: me}))).toBe('');
        expect(render(button({user: {...minji, is_bot: true}}))).toBe('');
        expect(render(button({user: {...minji, roles: 'system_guest'}}))).toBe('');
        expect(render(button({currentUser: {...me, roles: 'system_guest'}}))).toBe('');
        expect(render(button({currentUser: null}))).toBe('');
    });

    test('is a button named after the person, styled like the host popover actions', () => {
        const html = render(button());
        expect(html).toMatch(/^<button type="button" class="btn btn-tertiary btn-sm"/);
        expect(html).toContain('aria-label="민지님 칭찬하기"');
        expect(html).toContain('class="icon icon-star-outline" aria-hidden="true"');
        expect(html).toContain('>칭찬하기</button>');
        expect(render(button(), 'en')).toContain('aria-label="Recognize 민지"');
    });

    test('hides the popover, then runs /kudos @username', () => {
        (globalThis as {IS_REACT_ACT_ENVIRONMENT?: boolean}).IS_REACT_ACT_ENVIRONMENT = true;
        const calls: string[] = [];
        const hide = jest.fn(() => calls.push('hide'));
        const run = jest.fn((command: string) => calls.push(command));
        const container = document.createElement('div');
        const root = createRoot(container);
        act(() => {
            root.render(
                <IntlProvider
                    locale='ko'
                    messages={messages('ko')}
                >
                    {button({hide, run})}
                </IntlProvider>,
            );
        });

        act(() => {
            container.querySelector('button')!.click();
        });
        expect(calls).toEqual(['hide', '/kudos @minji']);
        act(() => root.unmount());
    });
});
