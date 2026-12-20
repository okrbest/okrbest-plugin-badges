import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {MutualPair, MutualRecognition} from 'types/recognition';

import MutualReviewSection from './mutual_review_section';

import {deferred, mountUI} from '../recognition_card/test_mount';

// The dialog renders in place: Escape hides it, and it reports when it has opened.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const {useEffect} = jest.requireActual('react');
    const Modal = ({show, onHide, onEntered, children}: {show: boolean; onHide: () => void; onEntered?: () => void; children?: React.ReactNode}) => {
        useEffect(() => {
            if (show) {
                onEntered?.();
            }
        }, [show]); // eslint-disable-line react-hooks/exhaustive-deps
        return show ? (
            <div
                data-modal='true'
                onKeyDown={(e) => e.key === 'Escape' && onHide()}
            >
                {children}
            </div>
        ) : null;
    };
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

const pair = (patch: Partial<MutualPair> = {}): MutualPair => ({
    user_a: 'u1',
    user_b: 'u2',
    count_ab: 3,
    points_ab: 60,
    count_ba: 2,
    points_ba: 1040,
    last_at: Date.UTC(2026, 11, 18, 3),
    can_review: true,
    ...patch,
});
const OTHER = pair({user_a: 'u3', user_b: 'me', can_review: false});

const recognition = (patch: Partial<MutualRecognition> = {}): MutualRecognition => ({
    id: 'r1',
    sender_id: 'u2',
    recipient_id: 'u1',
    points: 20,
    created_at: Date.UTC(2026, 11, 18, 3),
    permalink: 'http://localhost/team/pl/card1',
    ...patch,
});

const conflict = () => new RecognitionApiError({id: 'rr.reviews.already_reviewed', message: '이미 확인한 기록이에요.', status_code: 409});

describe('mutual review section', () => {
    let ui: ReturnType<typeof mountUI>;
    const loadNames = jest.fn();
    const onReviewed = jest.fn();
    beforeEach(() => {
        loadNames.mockClear();
        onReviewed.mockClear();
    });
    afterEach(() => ui?.unmount());

    const flush = () => act(async () => {
        await Promise.resolve();
        await Promise.resolve();
    });
    const mount = async (over: Partial<Record<keyof Client, jest.Mock>> = {}) => {
        const client = {
            getMutualPairs: jest.fn().mockResolvedValue({items: [pair(), OTHER], next_cursor: ''}),
            getMutualRecognitions: jest.fn().mockResolvedValue({items: [recognition()], next_cursor: ''}),
            reviewMutualPair: jest.fn().mockResolvedValue(undefined),
            ...over,
        } as unknown as Client & Record<string, jest.Mock>;
        ui = mountUI(
            <MutualReviewSection
                client={client}
                teamID='t1'
                nameOf={(id) => ({u1: '준호', u2: '소라', me: '하준'}[id] ?? '')}
                loadNames={loadNames}
                onReviewed={onReviewed}
            />,
        );
        await flush();
        return client;
    };
    const clean = (el: Element | null) => (el?.textContent ?? '').replace(/\s+/g, ' ');
    const text = () => clean(ui.container);
    const rows = () => Array.from(ui.container.querySelectorAll('.PointsAdminTab__pair'));
    const click = async (el: HTMLElement | undefined | null) => {
        await act(() => {
            el?.click();
        });
        await flush();
    };
    const buttonIn = (el: Element | null, name: string) => Array.from(el?.querySelectorAll('button') ?? []).find((b) => b.textContent === name);
    const modal = () => ui.container.querySelector('[data-modal]');
    const heading = () => ui.container.querySelector('h2');

    test('says what is counted, what is not, and what it does not mean', async () => {
        await mount();
        expect(text()).toContain('합쳐 5회 이상, 서로 2회 이상');
        expect(text()).toContain('부정행위라는 뜻은 아니에요');
        expect(text()).toContain('감사 메시지로 주고받은 포인트는 세지 않아요');
    });

    test('shows each pair with both directions and asks for the names', async () => {
        const client = await mount();
        expect(client.getMutualPairs).toHaveBeenCalledWith('t1', '');
        expect(rows()).toHaveLength(2);
        const first = clean(rows()[0]);
        expect(first).toContain('준호 님과 소라 님');
        expect(first).toContain('준호 님 → 소라 님 3회, 60P');
        expect(first).toContain('소라 님 → 준호 님 2회, 1,040P');
        expect(first).toContain('마지막 12월 18일');
        expect(clean(rows()[1])).toContain('알 수 없는 사용자 님과 하준 님');
        expect(loadNames).toHaveBeenCalledWith(['me', 'u1', 'u2', 'u3']);
    });

    test('an admin cannot review a pair they are part of', async () => {
        await mount();
        expect(buttonIn(rows()[0], '확인함으로 표시')).toBeTruthy();
        expect(buttonIn(rows()[1], '확인함으로 표시')).toBeUndefined();
        expect(clean(rows()[1])).toContain('다른 관리자가 확인해야 해요');
    });

    test('says when no one meets the criteria', async () => {
        await mount({getMutualPairs: jest.fn().mockResolvedValue({items: [], next_cursor: ''})});
        expect(text()).toContain('지금은 기준에 맞는 두 사람이 없어요.');
    });

    test('a failed list can be read again', async () => {
        const getMutualPairs = jest.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValue({items: [pair()], next_cursor: ''});
        await mount({getMutualPairs});
        expect(text()).toContain('목록을 불러오지 못했어요.');
        await click(ui.buttonNamed('다시 시도'));
        expect(rows()).toHaveLength(1);
    });

    test('more pairs follow, each shown once', async () => {
        const getMutualPairs = jest.fn().
            mockResolvedValueOnce({items: [pair()], next_cursor: 'c1'}).
            mockRejectedValueOnce(new Error('x')).
            mockResolvedValueOnce({items: [pair(), OTHER], next_cursor: ''});
        await mount({getMutualPairs});
        await click(ui.buttonNamed('더 보기'));
        expect(clean(ui.container.querySelector('[role="alert"]'))).toBe('목록을 더 불러오지 못했어요.');
        await click(ui.buttonNamed('더 보기'));
        expect(getMutualPairs).toHaveBeenLastCalledWith('t1', 'c1');
        expect(rows()).toHaveLength(2);
        expect(ui.buttonNamed('더 보기')).toBeUndefined();
    });

    test('opens the recognitions behind a pair', async () => {
        const getMutualRecognitions = jest.fn().
            mockResolvedValueOnce({items: [recognition()], next_cursor: 'c1'}).
            mockResolvedValueOnce({items: [recognition({id: 'r2', sender_id: 'u1', recipient_id: 'u2', permalink: null})], next_cursor: ''});
        await mount({getMutualRecognitions});
        expect(getMutualRecognitions).not.toHaveBeenCalled();
        const toggle = buttonIn(rows()[0], '칭찬 보기')!;
        expect(toggle.getAttribute('aria-expanded')).toBe('false');
        await click(toggle);
        expect(getMutualRecognitions).toHaveBeenCalledWith('t1', pair(), '');
        expect(toggle.getAttribute('aria-expanded')).toBe('true');
        expect(toggle.textContent).toBe('칭찬 접기');
        const list = document.getElementById(toggle.getAttribute('aria-controls')!)!;
        expect(clean(list)).toContain('소라 님 → 준호 님');
        expect(clean(list)).toContain('20P');
        expect(list.querySelector('a')?.getAttribute('href')).toBe('http://localhost/team/pl/card1');

        await click(buttonIn(list, '더 보기'));
        expect(getMutualRecognitions).toHaveBeenLastCalledWith('t1', pair(), 'c1');
        expect(list.querySelectorAll('li')).toHaveLength(2);
        expect(list.querySelectorAll('a')).toHaveLength(1);

        await click(toggle);
        expect(rows()[0].querySelectorAll('li')).toHaveLength(0);
        await click(toggle);
        expect(getMutualRecognitions).toHaveBeenCalledTimes(2);
    });

    test('recognitions that failed to load can be read again', async () => {
        const getMutualRecognitions = jest.fn().mockRejectedValueOnce(new Error('x')).mockResolvedValue({items: [recognition()], next_cursor: ''});
        await mount({getMutualRecognitions});
        await click(buttonIn(rows()[0], '칭찬 보기'));
        expect(clean(rows()[0])).toContain('칭찬을 불러오지 못했어요.');
        await click(buttonIn(rows()[0], '다시 시도'));
        expect(clean(rows()[0])).toContain('20P');
    });

    test('a pair that left the list says why and reads the list again', async () => {
        const client = await mount({getMutualRecognitions: jest.fn().mockRejectedValue(conflict())});
        await click(buttonIn(rows()[0], '칭찬 보기'));
        expect(clean(rows()[0])).toContain('이미 확인한 기록이에요.');
        await click(buttonIn(rows()[0], '다시 시도'));
        expect(client.getMutualPairs).toHaveBeenCalledTimes(2);
    });

    const type = (value: string) => act(() => {
        const el = ui.container.querySelector('#rr-review-note') as HTMLTextAreaElement;
        Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(el, value);
        el.dispatchEvent(new Event('input', {bubbles: true}));
    });
    const submit = () => modal()?.querySelector('button[type="submit"]') as HTMLButtonElement;

    test('marks a pair as reviewed with what was seen and a note', async () => {
        const sent = deferred<void>();
        const client = await mount({reviewMutualPair: jest.fn().mockReturnValue(sent.promise)});
        await click(buttonIn(rows()[0], '확인함으로 표시'));
        expect(clean(modal())).toContain('확인함으로 표시 · 준호 님과 소라 님');
        expect(clean(modal())).toContain('감사 기록에 남아요');
        await type('  같은 프로젝트 ');
        await click(submit());
        expect(client.reviewMutualPair).toHaveBeenCalledWith('t1', {user_a: 'u1', user_b: 'u2', through_at: pair().last_at, note: '같은 프로젝트'});
        expect(submit().disabled).toBe(true);
        expect(submit().textContent).toBe('표시하는 중…');
        await act(async () => sent.resolve());
        await flush();
        expect(modal()).toBeNull();
        expect(rows()).toHaveLength(1);
        expect(onReviewed).toHaveBeenCalledWith('준호 님과 소라 님을 확인함으로 표시했어요.');
        expect(document.activeElement).toBe(heading());
    });

    test('a review that is on its way cannot be cancelled', async () => {
        const sent = deferred<void>();
        await mount({reviewMutualPair: jest.fn().mockReturnValue(sent.promise)});
        await click(buttonIn(rows()[0], '확인함으로 표시'));
        await click(submit());
        const cancel = buttonIn(modal(), '취소') as HTMLButtonElement;
        expect(cancel.disabled).toBe(true);
        act(() => {
            modal()!.dispatchEvent(new KeyboardEvent('keydown', {key: 'Escape', bubbles: true}));
        });
        expect(modal()).not.toBeNull();
        await act(async () => sent.reject(new Error('x')));
        await flush();
        expect(clean(modal()!.querySelector('[role="alert"]'))).toBe('확인함으로 표시하지 못했어요. 다시 시도해 주세요.');
        expect(cancel.disabled).toBe(false);
    });

    test('closing the dialog changes nothing and goes back to the button', async () => {
        const client = await mount();
        const opener = buttonIn(rows()[0], '확인함으로 표시')!;
        await click(opener);
        await click(buttonIn(modal(), '취소'));
        expect(modal()).toBeNull();
        expect(document.activeElement).toBe(opener);
        expect(client.reviewMutualPair).not.toHaveBeenCalled();
        expect(client.getMutualPairs).toHaveBeenCalledTimes(1);
    });

    test('a failure keeps the dialog and the note', async () => {
        await mount({reviewMutualPair: jest.fn().mockRejectedValue(new Error('x'))});
        await click(buttonIn(rows()[0], '확인함으로 표시'));
        await type('메모');
        await click(submit());
        expect(clean(modal()!.querySelector('[role="alert"]'))).toBe('확인함으로 표시하지 못했어요. 다시 시도해 주세요.');
        expect((ui.container.querySelector('#rr-review-note') as HTMLTextAreaElement).value).toBe('메모');
        expect(submit().disabled).toBe(false);
    });

    test('a pair that was reviewed meanwhile says so, and closing reads the list again', async () => {
        const client = await mount({reviewMutualPair: jest.fn().mockRejectedValue(conflict())});
        await click(buttonIn(rows()[0], '확인함으로 표시'));
        await click(submit());
        expect(clean(modal()!.querySelector('[role="alert"]'))).toBe('이미 확인한 기록이에요.');
        expect(submit().disabled).toBe(true);
        await click(buttonIn(modal(), '취소'));
        expect(client.getMutualPairs).toHaveBeenCalledTimes(2);
        expect(document.activeElement).toBe(heading());
        expect(onReviewed).not.toHaveBeenCalled();
    });
});
