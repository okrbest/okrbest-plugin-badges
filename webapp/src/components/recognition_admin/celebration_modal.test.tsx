import React, {act} from 'react';

import CelebrationModal, {checkDraft, datesOf, daysIn, draftOf} from './celebration_modal';
import type {DatesDraft} from './celebration_modal';
import {render} from './test_utils';

import {mountUI} from '../recognition_card/test_mount';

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

type Props = React.ComponentProps<typeof CelebrationModal>;

const EMPTY: DatesDraft = {month: '', day: '', hireDate: ''};

function element(props: Partial<Props> = {}) {
    return (
        <CelebrationModal
            show={true}
            name='김민지'
            draft={EMPTY}
            onChange={jest.fn()}
            saving={false}
            fieldErrors={{}}
            formError=''
            onSubmit={jest.fn()}
            onErrors={jest.fn()}
            onCancel={jest.fn()}
            onExited={jest.fn()}
            {...props}
        />
    );
}

const modal = (props: Partial<Props> = {}, locale = 'ko') => render(element(props), locale);

const options = (html: string, id: string) => {
    const select = html.match(new RegExp(`<select[^>]*id="${id}"[^>]*>([^]*?)</select>`))?.[1] ?? '';
    return Array.from(select.matchAll(/<option value="([^"]*)"/g)).map((m) => m[1]);
};

const submit = (html: string) => html.match(/<button[^>]*type="submit"[^>]*>[^]*?<\/button>/)?.[0] ?? '';

describe('celebration modal', () => {
    test('names the person and labels each field', () => {
        const html = modal();
        expect(html).toContain('김민지 님의 축하 정보');
        expect(html).toContain('<legend');
        expect(html).toContain('생일');
        expect(html).toMatch(/<label[^>]*for="rr-celebration-month"[^>]*>월<\/label>/);
        expect(html).toMatch(/<label[^>]*for="rr-celebration-day"[^>]*>일<\/label>/);
        expect(html).toMatch(/<label[^>]*for="rr-celebration-hire"[^>]*>입사일<\/label>/);
        expect(html).toMatch(/<input[^>]*type="date"[^>]*min="1900-01-01"|<input[^>]*min="1900-01-01"[^>]*type="date"/);
        expect(html).toContain('aria-label="생일 비우기"');
        expect(html).toContain('aria-label="입사일 비우기"');
        expect(html).toContain('취소');
        expect(submit(html)).toContain('저장');
    });

    test('offers twelve months and the days of the chosen month', () => {
        expect(options(modal(), 'rr-celebration-month')).toEqual(['', '1', '2', '3', '4', '5', '6', '7', '8', '9', '10', '11', '12']);
        expect(modal()).toContain('>1월<');
        expect(options(modal({draft: {...EMPTY, month: '2'}}), 'rr-celebration-day')).toHaveLength(30);
        expect(options(modal({draft: {...EMPTY, month: '4'}}), 'rr-celebration-day')).toHaveLength(31);
        expect(options(modal({draft: {...EMPTY, month: '12'}}), 'rr-celebration-day')).toHaveLength(32);
        expect(options(modal(), 'rr-celebration-day')).toEqual(['']);
    });

    test('shows a field error beside its field and ties it to the field', () => {
        const html = modal({fieldErrors: {birthday: '생일이 틀렸어요', hire_date: '입사일이 틀렸어요'}});
        expect(html).toContain('생일이 틀렸어요');
        expect(html).toContain('입사일이 틀렸어요');
        expect(html).toMatch(/id="rr-celebration-month"[^>]*aria-invalid="true"|aria-invalid="true"[^>]*id="rr-celebration-month"/);
        expect(html).toMatch(/aria-describedby="rr-celebration-hire-error"/);
        expect(html).toContain('RecognitionAdmin__fieldError');
    });

    test('shows a save error as an alert', () => {
        const html = modal({formError: '저장하지 못했어요'});
        expect(html).toMatch(/role="alert"[^>]*>[^]*저장하지 못했어요/);
    });

    test('blocks saving while a save is going on', () => {
        const button = submit(modal({saving: true}));
        expect(button).toContain('disabled');
        expect(button).toContain('저장 중…');
    });

    test('renders in English', () => {
        const html = modal({draft: {...EMPTY, month: '1'}}, 'en');
        expect(html).toContain('Celebration dates for 김민지');
        expect(html).toContain('>January<');
        expect(html).toContain('Clear birthday');
    });
});

describe('celebration modal actions', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const change = (id: string, value: string) => act(() => {
        const field = ui.container.querySelector(`#${id}`) as HTMLSelectElement | HTMLInputElement;
        const proto = field instanceof HTMLSelectElement ? HTMLSelectElement.prototype : HTMLInputElement.prototype;
        Object.getOwnPropertyDescriptor(proto, 'value')?.set?.call(field, value);
        field.dispatchEvent(new Event(field instanceof HTMLSelectElement ? 'change' : 'input', {bubbles: true}));
    });

    const press = (text: string) => act(() => {
        ui.buttonNamed(text)?.click();
    });

    test('drops a day the new month does not have', () => {
        const onChange = jest.fn();
        ui = mountUI(element({draft: {month: '1', day: '31', hireDate: ''}, onChange}));
        change('rr-celebration-month', '2');
        expect(onChange).toHaveBeenLastCalledWith({month: '2', day: '', hireDate: ''});
        change('rr-celebration-month', '3');
        expect(onChange).toHaveBeenLastCalledWith({month: '3', day: '31', hireDate: ''});
    });

    test('clears each value with its own button', () => {
        const onChange = jest.fn();
        ui = mountUI(element({draft: {month: '3', day: '14', hireDate: '2023-05-02'}, onChange}));
        act(() => {
            (ui.container.querySelector('[aria-label="생일 비우기"]') as HTMLButtonElement).click();
        });
        expect(onChange).toHaveBeenLastCalledWith({month: '', day: '', hireDate: '2023-05-02'});
        act(() => {
            (ui.container.querySelector('[aria-label="입사일 비우기"]') as HTMLButtonElement).click();
        });
        expect(onChange).toHaveBeenLastCalledWith({month: '3', day: '14', hireDate: ''});
    });

    test('reports wrong values instead of saving them', () => {
        const onSubmit = jest.fn();
        const onErrors = jest.fn();
        ui = mountUI(element({draft: {month: '3', day: '', hireDate: '1899-12-31'}, onSubmit, onErrors}));
        press('저장');
        expect(onSubmit).not.toHaveBeenCalled();
        expect(onErrors).toHaveBeenCalledWith({
            birthday: '월과 일을 모두 고르거나 둘 다 비워 주세요.',
            hire_date: '입사일은 1900-01-01 이후의 날짜로 넣어 주세요.',
        });
    });

    test('saves right values', () => {
        const onSubmit = jest.fn();
        const onErrors = jest.fn();
        ui = mountUI(element({draft: {month: '2', day: '29', hireDate: ''}, onSubmit, onErrors}));
        press('저장');
        expect(onSubmit).toHaveBeenCalledTimes(1);
        expect(onErrors).not.toHaveBeenCalled();
    });
});

describe('celebration draft', () => {
    test('reads saved dates into the form and back', () => {
        const saved = {birthday: {month: 3, day: 14}, hire_date: '2023-05-02'};
        expect(draftOf(saved)).toEqual({month: '3', day: '14', hireDate: '2023-05-02'});
        expect(datesOf(draftOf(saved))).toEqual(saved);
        expect(draftOf({birthday: null, hire_date: null})).toEqual(EMPTY);
        expect(datesOf(EMPTY)).toEqual({birthday: null, hire_date: null});
    });

    test('knows how many days each month has, with February 29', () => {
        expect([1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12].map(daysIn)).toEqual([31, 29, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31]);
    });

    test('checks the values the server would refuse', () => {
        expect(checkDraft(EMPTY)).toEqual({});
        expect(checkDraft({month: '2', day: '29', hireDate: '1900-01-01'})).toEqual({});
        expect(checkDraft({month: '', day: '5', hireDate: ''})).toEqual({birthday: true});
        expect(checkDraft({month: '5', day: '', hireDate: ''})).toEqual({birthday: true});
        expect(checkDraft({month: '4', day: '31', hireDate: ''})).toEqual({birthday: true});
        for (const bad of ['1899-12-31', '2023-02-30', '2023-5-2', 'nope']) {
            expect(checkDraft({month: '', day: '', hireDate: bad})).toEqual({hire_date: true});
        }
    });
});
