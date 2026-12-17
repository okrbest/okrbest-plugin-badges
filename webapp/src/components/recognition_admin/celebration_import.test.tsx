import type Client from 'client/api';
import {RecognitionApiError} from 'client/api';
import React, {act} from 'react';

import type {CelebrationImportResult} from 'types/recognition';

import CelebrationImport, {MAX_CSV_BYTES} from './celebration_import';
import {render} from './test_utils';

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

const CSV = 'username,birthday,hire_date\nminji,03-14,2023-05-02\n';

const PREVIEW: CelebrationImportResult = {
    added: 3,
    changed: 1,
    unchanged: 2,
    errors: [
        {line: 5, value: 'nobody', reason: 'user_not_found'},
        {line: 8, value: 'junho', reason: 'bad_hire_date'},
    ],
    applied: false,
};

type FakeClient = Client & {importCelebrations: jest.Mock};

const fakeClient = (importCelebrations = jest.fn().mockResolvedValue(PREVIEW)) => ({importCelebrations} as unknown as FakeClient);

const flush = () => act(async () => {
    for (let i = 0; i < 5; i++) {
        // FileReader answers on a later task.
        // eslint-disable-next-line no-await-in-loop
        await new Promise((resolve) => setTimeout(resolve, 0));
    }
});

describe('celebration import', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const mount = (client: FakeClient, props: Partial<React.ComponentProps<typeof CelebrationImport>> = {}) => {
        ui = mountUI(
            <CelebrationImport
                show={true}
                client={client}
                teamID='t1'
                onApplied={jest.fn()}
                onCancel={jest.fn()}
                onExited={jest.fn()}
                {...props}
            />,
        );
    };

    const choose = (file: File) => act(() => {
        const input = ui.container.querySelector('input[type="file"]') as HTMLInputElement;
        Object.defineProperty(input, 'files', {value: [file], configurable: true});
        input.dispatchEvent(new Event('change', {bubbles: true}));
    });

    const applyButton = () => ui.container.querySelector('button[type="submit"]') as HTMLButtonElement;
    const text = () => ui.container.textContent ?? '';

    test('explains the file and waits for one', () => {
        mount(fakeClient());
        expect(text()).toContain('CSV로 등록');
        expect(text()).toContain('username,birthday,hire_date');
        expect(text()).toContain('사용자명,생일,입사일');
        expect(text()).toContain('생일은 MM-DD, 입사일은 YYYY-MM-DD예요. 빈 칸은 바꾸지 않아요.');
        const input = ui.container.querySelector('input[type="file"]') as HTMLInputElement;
        expect(input.getAttribute('accept')).toBe('.csv,text/csv');
        expect(ui.container.querySelector(`label[for="${input.id}"]`)?.textContent).toBe('파일 고르기');
        expect(applyButton().disabled).toBe(true);
    });

    test('checks a chosen file at once and shows what would change', async () => {
        const answer = deferred<CelebrationImportResult>();
        const client = fakeClient(jest.fn().mockReturnValue(answer.promise));
        mount(client);
        choose(new File([CSV], 'members.csv', {type: 'text/csv'}));
        await flush();
        expect(client.importCelebrations).toHaveBeenCalledWith('t1', CSV, false);
        expect(text()).toContain('members.csv');
        expect(text()).toContain('확인하는 중…');
        expect(applyButton().disabled).toBe(true);
        await act(async () => {
            answer.resolve(PREVIEW);
        });
        expect(text()).not.toContain('확인하는 중…');
        expect(text()).toContain('추가 3명 · 변경 1명 · 그대로 2명');
        expect(text()).toContain('틀린 줄 2개');
        const items = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__importErrors li')).map((li) => li.textContent);
        expect(items).toEqual(['5번째 줄 nobody — 사용자를 찾을 수 없어요', '8번째 줄 junho — 입사일 형식이 틀렸어요']);
        expect(applyButton().textContent).toBe('맞는 4명 반영');
        expect(applyButton().disabled).toBe(false);
    });

    test('reads a file Korean Excel saved as CP949 and sends it as text', async () => {
        // "사용자명,생일,입사일\n김민지,03-14,\n" in CP949, the encoding of Excel's default CSV in Korean.
        const cp949 = new Uint8Array([187, 231, 191, 235, 192, 218, 184, 237, 44, 187, 253, 192, 207, 44, 192, 212, 187, 231, 192, 207, 10, 177, 232, 185, 206, 193, 246, 44, 48, 51, 45, 49, 52, 44, 10]);
        const client = fakeClient();
        mount(client);
        choose(new File([cp949], 'hr.csv'));
        await flush();
        expect(client.importCelebrations).toHaveBeenCalledWith('t1', '사용자명,생일,입사일\n김민지,03-14,\n', false);
    });

    test('keeps a UTF-8 file with Korean as it is', async () => {
        const korean = '사용자명,생일,입사일\n김민지,03-14,\n';
        const client = fakeClient();
        mount(client);
        choose(new File([korean], 'hr.csv'));
        await flush();
        expect(client.importCelebrations).toHaveBeenCalledWith('t1', korean, false);
    });

    test('says why each line is wrong', async () => {
        const reasons: Array<[CelebrationImportResult['errors'][number]['reason'], string]> = [
            ['user_not_found', '사용자를 찾을 수 없어요'],
            ['not_member', '이 팀 구성원이 아니에요'],
            ['bad_birthday', '생일 형식이 틀렸어요'],
            ['bad_hire_date', '입사일 형식이 틀렸어요'],
            ['duplicate', '앞에서 이미 나온 사람이에요'],
            ['empty', '생일과 입사일이 모두 비었어요'],
        ];
        const errors = reasons.map(([reason], i) => ({line: i + 2, value: `p${i}`, reason}));
        mount(fakeClient(jest.fn().mockResolvedValue({...PREVIEW, errors})));
        choose(new File([CSV], 'a.csv'));
        await flush();
        const items = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__importErrors li')).map((li) => li.textContent);
        expect(items).toEqual(reasons.map(([, words], i) => `${i + 2}번째 줄 p${i} — ${words}`));
    });

    test('blocks applying when no line is right', async () => {
        mount(fakeClient(jest.fn().mockResolvedValue({added: 0, changed: 0, unchanged: 4, errors: [], applied: false})));
        choose(new File([CSV], 'a.csv'));
        await flush();
        expect(text()).toContain('추가 0명 · 변경 0명 · 그대로 4명');
        expect(text()).not.toContain('틀린 줄');
        expect(applyButton().textContent).toBe('맞는 0명 반영');
        expect(applyButton().disabled).toBe(true);
    });

    test('applies the same file and reports how many were saved', async () => {
        const importCelebrations = jest.fn().
            mockResolvedValueOnce(PREVIEW).
            mockResolvedValueOnce({...PREVIEW, applied: true});
        const onApplied = jest.fn();
        mount(fakeClient(importCelebrations), {onApplied});
        choose(new File([CSV], 'a.csv'));
        await flush();
        act(() => {
            applyButton().click();
        });
        await flush();
        expect(importCelebrations).toHaveBeenLastCalledWith('t1', CSV, true);
        expect(onApplied).toHaveBeenCalledWith(4);
    });

    test('keeps the dialog open with a reason when applying fails', async () => {
        const importCelebrations = jest.fn().
            mockResolvedValueOnce(PREVIEW).
            mockRejectedValueOnce(new Error('down'));
        const onApplied = jest.fn();
        mount(fakeClient(importCelebrations), {onApplied});
        choose(new File([CSV], 'a.csv'));
        await flush();
        act(() => {
            applyButton().click();
        });
        await flush();
        expect(onApplied).not.toHaveBeenCalled();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('반영하지 못했어요. 다시 시도해 주세요.');
        expect(applyButton().disabled).toBe(false);
    });

    test('does not send a file over 1 MiB', async () => {
        const client = fakeClient();
        mount(client);
        choose(new File(['x'.repeat(MAX_CSV_BYTES + 1)], 'big.csv'));
        await flush();
        expect(client.importCelebrations).not.toHaveBeenCalled();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('1\u00a0MiB가 넘는 파일은 올릴 수 없어요. 나눠서 올려 주세요.');
        expect(applyButton().disabled).toBe(true);
    });

    test('shows the reason the server refused the file', async () => {
        const refused = new RecognitionApiError({id: 'rr.celebrations.csv_header', message: '열 이름을 확인해 주세요.', status_code: 400, field: 'csv'} as never);
        mount(fakeClient(jest.fn().mockRejectedValue(refused)));
        choose(new File([CSV], 'a.csv'));
        await flush();
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toContain('열 이름을 확인해 주세요.');
        expect(applyButton().disabled).toBe(true);
    });

    test('keeps the answer for the newest file only', async () => {
        const first = deferred<CelebrationImportResult>();
        const second = deferred<CelebrationImportResult>();
        mount(fakeClient(jest.fn().mockReturnValueOnce(first.promise).mockReturnValueOnce(second.promise)));
        choose(new File([CSV], 'old.csv'));
        await flush();
        choose(new File([CSV], 'new.csv'));
        await flush();
        await act(async () => {
            second.resolve({...PREVIEW, added: 7});
        });
        await act(async () => {
            first.resolve(PREVIEW);
        });
        expect(text()).toContain('추가 7명');
        expect(text()).toContain('new.csv');
    });
});

test('celebration import renders in English', () => {
    const html = render(
        <CelebrationImport
            show={true}
            client={fakeClient()}
            teamID='t1'
            onApplied={jest.fn()}
            onCancel={jest.fn()}
            onExited={jest.fn()}
        />,
        'en',
    );
    expect(html).toContain('Import from CSV');
    expect(html).toContain('Choose file');
    expect(html).toContain('Birthdays are MM-DD and hire dates YYYY-MM-DD. Empty cells are left as they are.');
});
