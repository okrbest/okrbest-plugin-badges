import React from 'react';

import BadgeList from './badge_list';

jest.mock('utils/markdown', () => ({markdown: (text: string) => text}));
jest.mock('client/api', () => jest.fn());
jest.mock('mattermost-redux/actions/emojis', () => ({systemEmojis: new Set()}));

// The host provides react-bootstrap at runtime (webpack external); it is not installed for tests.
jest.mock('react-bootstrap', () => ({
    OverlayTrigger: ({children}: {children: React.ReactNode}) => children,
    Tooltip: ({children}: {children: React.ReactNode}) => children,
}), {virtual: true});

type Element = React.ReactElement<{id?: string; children?: React.ReactNode}>;

function findById(node: React.ReactNode, id: string): Element | null {
    if (!React.isValidElement(node)) {
        return null;
    }
    const el = node as Element;
    if (el.props.id === id) {
        return el;
    }
    for (const child of React.Children.toArray(el.props.children)) {
        const found = findById(child, id);
        if (found) {
            return found;
        }
    }
    return null;
}

function badge(i: number) {
    return {
        id: i,
        name: `Badge ${i}`,
        description: `Description ${i}`,
        image: 'trophy',
        image_type: 'emoji',
        type: 1,
        multiple: false,
        created_by: 'creator',
        time: '2026-12-03T00:00:00Z',
        granted_by: 'granter',
        granted_by_name: 'granter',
        reason: '',
    };
}

describe('BadgeList', () => {
    test('gives every badge in the popover list a unique key', () => {
        const Wrapped = (BadgeList as unknown as {WrappedComponent: new (props: unknown) => React.Component}).WrappedComponent;
        const intl = {
            formatMessage: ({defaultMessage}: {defaultMessage: string}) => defaultMessage,
            formatDate: () => 'date',
        };
        const instance = new Wrapped({
            intl,
            user: {id: 'user1', username: 'user1'},
            currentUserID: 'user1',
            openRHS: null,
            hide: jest.fn(),
            actions: {},
        });

        // Badges 1-3 share a grant time; the last is badge 1 granted again (a "multiple" badge).
        const regrant = {...badge(1), time: '2026-12-03T00:00:01Z'};
        instance.state = {badges: [...[1, 2, 3].map(badge), regrant], loaded: true};

        const container = findById(instance.render(), 'contentContainer');
        expect(container).not.toBeNull();

        // The badge list is the first child: an array that React renders as a list.
        const list = (container!.props.children as React.ReactNode[])[0] as Element[];
        expect(Array.isArray(list)).toBe(true);
        expect(list).toHaveLength(4);
        const keys = list.map((el) => el.key);
        expect(keys.every((k) => k !== null && k !== undefined)).toBe(true);
        expect(new Set(keys).size).toBe(keys.length);
    });
});
