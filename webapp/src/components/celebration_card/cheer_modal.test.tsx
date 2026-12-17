import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import CheerModal from './cheer_modal';

import {render} from '../recognition_admin/test_utils';
import {deferred, mountUI} from '../recognition_card/test_mount';

jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? <div data-modal='true'>{children}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

type Props = React.ComponentProps<typeof CheerModal>;

function element(props: Partial<Props> = {}) {
    return (
        <CheerModal
            show={true}
            name='@minji'
            onSend={jest.fn().mockResolvedValue(undefined)}
            onClose={jest.fn()}
            onExited={jest.fn()}
            {...props}
        />
    );
}

describe('cheer modal', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const input = () => ui.container.querySelector('#rr-cheer-message') as HTMLInputElement;
    const send = () => ui.container.querySelector('button[type="submit"]') as HTMLButtonElement;
    const type = (value: string) => act(() => {
        Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set?.call(input(), value);
        input().dispatchEvent(new Event('input', {bubbles: true}));
    });
    const submit = () => act(() => {
        send().click();
    });

    test('asks for a one-line note to the person', () => {
        const html = render(element());
        expect(html).toContain('@minji 님에게 축하 한마디');
        expect(html).toMatch(/<label[^>]*for="rr-cheer-message"[^>]*>축하 메시지<\/label>/);
        expect(html).toMatch(/<input[^>]*id="rr-cheer-message"[^>]*type="text"[^>]*maxLength="200"/);
        expect(html).toContain('0/200');
        expect(html).toContain('취소');
        expect(html).toMatch(/<button type="submit"[^>]*>보내기<\/button>/);
        expect(render(element(), 'en')).toContain('A note for @minji');
    });

    test('counts the characters as they are typed', () => {
        ui = mountUI(element());
        type('생일 축하해요! 🎉');
        expect(ui.container.textContent).toContain('10/200');
    });

    test('asks for a message instead of sending an empty one', () => {
        const onSend = jest.fn();
        ui = mountUI(element({onSend}));
        type('   ');
        submit();
        expect(onSend).not.toHaveBeenCalled();
        expect(ui.container.querySelector('#rr-cheer-error')?.textContent).toBe('축하 메시지를 써 주세요.');
        expect(input().getAttribute('aria-invalid')).toBe('true');
        expect(document.activeElement).toBe(input());
    });

    test('sends the trimmed message, blocks the button meanwhile and closes', async () => {
        const answer = deferred<void>();
        const onSend = jest.fn().mockReturnValue(answer.promise);
        const onClose = jest.fn();
        ui = mountUI(element({onSend, onClose}));
        type('  축하해요  ');
        submit();
        expect(onSend).toHaveBeenCalledWith('축하해요');
        expect(send().disabled).toBe(true);
        expect(send().textContent).toBe('보내는 중…');
        submit();
        expect(onSend).toHaveBeenCalledTimes(1);
        await act(async () => {
            answer.resolve();
        });
        expect(onClose).toHaveBeenCalledTimes(1);
    });

    test('says why the server refused and stays open', async () => {
        const reasons: Array<[string, string]> = [
            ['rr.celebrations.cannot_post', '이 채널에 글을 쓸 수 없어 보내지 못했어요.'],
            ['rr.celebrations.cannot_cheer', '이 팀 구성원만 축하할 수 있어요.'],
            ['rr.celebrations.own_card', '내 카드에는 댓글로 인사해 보세요.'],
            ['rr.celebrations.message', '축하 메시지는 1~200자로 써 주세요.'],
            ['rr.not_found', '축하 카드를 찾을 수 없어요.'],
            ['rr.internal', '보내지 못했어요. 다시 시도해 주세요.'],
        ];
        for (const [id, words] of reasons) {
            const onClose = jest.fn();
            const refused = new RecognitionApiError({id, message: 'server words', status_code: 400} as never);
            ui = mountUI(element({onSend: jest.fn().mockRejectedValue(refused), onClose}));
            type('축하해요');
            submit();
            // eslint-disable-next-line no-await-in-loop
            await act(async () => undefined);
            expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe(words);
            expect(onClose).not.toHaveBeenCalled();
            expect(send().disabled).toBe(false);
            ui.unmount();
        }
        ui = mountUI(element({onSend: jest.fn().mockRejectedValue(new Error('offline'))}));
        type('축하해요');
        submit();
        await act(async () => undefined);
        expect(input().getAttribute('aria-invalid')).toBeNull();
        ui.unmount();

        // The server counts characters its own way; its length refusal belongs to the field.
        ui = mountUI(element({onSend: jest.fn().mockRejectedValue(new RecognitionApiError({id: 'rr.celebrations.message', message: 'x', status_code: 400} as never))}));
        type('🎉'.repeat(150));
        submit();
        await act(async () => undefined);
        expect(input().getAttribute('aria-invalid')).toBe('true');
        const described = (input().getAttribute('aria-describedby') ?? '').split(' ').map((id) => document.getElementById(id)?.textContent);
        expect(described).toContain('축하 메시지는 1~200자로 써 주세요.');
        expect(document.activeElement).toBe(input());
        type('축하해요');
        expect(input().getAttribute('aria-invalid')).toBeNull();
        ui.unmount();

        ui = mountUI(element({onSend: jest.fn().mockRejectedValue(new Error('offline'))}));
        type('축하해요');
        submit();
        await act(async () => undefined);
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('보내지 못했어요. 다시 시도해 주세요.');
    });
});
