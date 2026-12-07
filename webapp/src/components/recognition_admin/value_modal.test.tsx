import React from 'react';

import {render} from './test_utils';
import ValueModal from './value_modal';

// The host provides react-bootstrap at runtime (webpack external); it is not installed for tests.
jest.mock('react-bootstrap', () => {
    const pass = ({children}: {children?: React.ReactNode}) => children;
    const Modal = ({show, children}: {show: boolean; children?: React.ReactNode}) => (show ? <div data-modal='true'>{children}</div> : null);
    Modal.Header = pass;
    Modal.Title = ({children, id}: {children?: React.ReactNode; id?: string}) => <h2 id={id}>{children}</h2>;
    Modal.Body = pass;
    Modal.Footer = pass;
    return {Modal};
}, {virtual: true});

type Props = React.ComponentProps<typeof ValueModal>;

function modal(props: Partial<Props> = {}, locale = 'ko') {
    return render(
        <ValueModal
            show={true}
            mode='add'
            draft={{name: '', description: '', emoji: '', active: true}}
            onChange={jest.fn()}
            saving={false}
            fieldErrors={{}}
            formError=''
            existing={null}
            emojiFound={true}
            renderEmoji={(name) => <i data-emoji={name}/>}
            onSubmit={jest.fn()}
            onReactivate={jest.fn()}
            onCancel={jest.fn()}
            onExited={jest.fn()}
            {...props}
        />,
        locale,
    );
}

const submit = (html: string) => html.match(/<button[^>]*type="submit"[^>]*>[^]*?<\/button>/)?.[0] ?? '';

describe('value modal', () => {
    test('adds with an add title and an add button, without the active switch', () => {
        const html = modal({draft: {name: '주도성', description: '', emoji: '', active: true}});
        expect(html).toContain('가치 추가');
        expect(submit(html)).toContain('추가');
        expect(html).toContain('취소');
        expect(html).not.toContain('type="checkbox"');
    });

    test('edits with an edit title, a save button and the active switch', () => {
        const html = modal({mode: 'edit', draft: {name: '주도성', description: '', emoji: '', active: false}});
        expect(html).toContain('가치 편집');
        expect(submit(html)).toContain('저장');
        expect(html).toContain('type="checkbox"');
        expect(html).toContain('사용 중');
    });

    test('counts characters against the limits', () => {
        const html = modal({draft: {name: '주도성', description: '먼저', emoji: '', active: true}});
        expect(html).toContain('3/30');
        expect(html).toContain('2/200');
        expect(html).toContain('maxLength="30"');
        expect(html).toContain('maxLength="200"');
    });

    test('cannot submit without a name or while saving', () => {
        expect(submit(modal())).toContain('disabled');
        expect(submit(modal({draft: {name: '   ', description: '', emoji: '', active: true}}))).toContain('disabled');
        expect(submit(modal({draft: {name: '주도성', description: '', emoji: '', active: true}}))).not.toContain('disabled');
        expect(submit(modal({draft: {name: '주도성', description: '', emoji: '', active: true}, saving: true}))).toContain('disabled');
    });

    test('previews the emoji or says it cannot be found', () => {
        let html = modal({draft: {name: 'a', description: '', emoji: 'rocket', active: true}});
        expect(html).toContain('data-emoji="rocket"');

        html = modal({draft: {name: 'a', description: '', emoji: 'nope', active: true}, emojiFound: false});
        expect(html).toContain('이모지를 찾을 수 없어요');
        expect(html).not.toContain('data-emoji');

        html = modal({draft: {name: 'a', description: '', emoji: 'Rocket!', active: true}});
        expect(html).toContain('영문 소문자, 숫자, _ + - 만 쓸 수 있어요');
        expect(submit(html)).toContain('disabled');
    });

    test('shows a server error under its field', () => {
        const html = modal({draft: {name: '주도성', description: '', emoji: '', active: true}, fieldErrors: {name: '같은 이름의 가치가 있어요.'}});
        expect(html).toContain('같은 이름의 가치가 있어요.');
        expect(html).toMatch(/id="rr-value-name"[^>]*aria-invalid="true"|aria-invalid="true"[^>]*id="rr-value-name"/);
        expect(html).toContain('rr-value-name-error');
    });

    test('offers to reuse a value with the same name that is not in use', () => {
        const existing = {id: 'v1', name: '주도성', active: false};
        let html = modal({draft: {name: '주도성', description: '', emoji: '', active: true}, fieldErrors: {name: '같은 이름의 가치가 있어요.'}, existing});
        expect(html).toContain('다시 사용');

        html = modal({draft: {name: '주도성', description: '', emoji: '', active: true}, fieldErrors: {name: '같은 이름의 가치가 있어요.'}, existing: {...existing, active: true}});
        expect(html).not.toContain('다시 사용');
    });

    test('shows a general error', () => {
        expect(modal({formError: '변경하지 못했어요. 다시 시도하세요.'})).toContain('변경하지 못했어요. 다시 시도하세요.');
    });

    test('renders in English', () => {
        const html = modal({mode: 'edit', draft: {name: 'a', description: '', emoji: '', active: true}}, 'en');
        expect(html).toContain('Edit value');
        expect(html).toContain('Description (optional)');
    });
});
