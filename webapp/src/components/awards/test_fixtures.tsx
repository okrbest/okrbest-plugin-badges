import React, {act} from 'react';

import type {AwardCycle, AwardPerson} from 'types/recognition';

// Shared by the award tests.
export const person = (id: string, name: string): AwardPerson => ({id, username: id, display_name: name});

export const awardCycle = (patch: Partial<AwardCycle> = {}): AwardCycle => ({
    id: 'c1',
    name: '이달의 동료',
    description: '서로 도운 동료',
    starts_on: '2027-01-01',
    ends_on: '2027-01-10',
    status: 'nominating',
    scope_unit: null,
    badge: {id: 'b1', name: '이달의 배지', image: 'trophy', image_type: 'emoji'},
    can_nominate: true,
    is_committee: false,
    my_nomination: null,
    ...patch,
});

// votingCycle is a cycle whose vote is open (specs/024-award-voting).
export const votingCycle = (patch: Partial<AwardCycle> = {}): AwardCycle => awardCycle({
    status: 'voting',
    can_nominate: false,
    selection: 'vote',
    vote_ends_on: '2027-01-13',
    bonus_points: 0,
    can_vote: true,
    my_vote: null,
    voters: null,
    ...patch,
});

// mockBootstrap draws a dialog in place; Escape asks it to close. It pulls the focus back when
// it lands outside. In the browser the host's modal was seen to let Tab out; the plugin's Modal
// keeps Tab inside instead
// (components/utils/dialog.tsx).
export function mockBootstrap() {
    const {useEffect, useRef} = jest.requireActual('react');
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Shown = ({onHide, children}: {onHide: () => void; children?: React.ReactNode}) => {
        const box = useRef(null);
        useEffect(() => {
            const keep = (e: FocusEvent) => {
                const el = box.current as HTMLElement | null;
                if (el && !el.contains(e.target as Node)) {
                    el.focus();
                }
            };
            document.addEventListener('focusin', keep);
            return () => document.removeEventListener('focusin', keep);
        }, []);
        return (
            <div
                ref={box}
                data-modal='true'
                tabIndex={-1}
                onKeyDown={(e) => e.key === 'Escape' && onHide()}
            >{children}</div>
        );
    };
    const Modal = ({show, onHide, children}: {show: boolean; onHide: () => void; children?: React.ReactNode}) => (show ? (
        <Shown onHide={onHide}>{children}</Shown>
    ) : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}

export const flush = () => act(async () => {
    for (let i = 0; i < 5; i++) {
        await Promise.resolve(); // eslint-disable-line no-await-in-loop
    }
});

export const click = (el: Element | null | undefined) => act(() => {
    (el as HTMLElement).click();
});

export const typeInto = (el: Element | null, value: string) => act(() => {
    const proto = el?.tagName === 'TEXTAREA' ? HTMLTextAreaElement.prototype : HTMLInputElement.prototype;
    Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(el, value);
    el?.dispatchEvent(new Event('input', {bubbles: true}));
});

export const pressEscape = (el: Element | null) => act(() => {
    el?.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
});
