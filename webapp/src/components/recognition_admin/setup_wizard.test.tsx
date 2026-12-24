import React, {act} from 'react';

import type {TeamRecognitionSettings} from 'types/recognition';

import type {SetupProgress} from './setup_plan';
import SetupWizard from './setup_wizard';
import type {StarterBadge} from './setup_wizard';
import {render} from './test_utils';

import {mountUI} from '../recognition_card/test_mount';

type Props = React.ComponentProps<typeof SetupWizard>;

const settings = {
    team_id: 'team1',
    recognition_channel: null,
    timezone: 'Asia/Seoul',
    updated_by: '',
    updated_at: 0,
    can_manage: true,
    leader_duty_ids: [],
    org: {available: false, duties: []},
    points: {enabled: false, monthly_allowance: 100, per_recipient_max: 20, krw_value: null, show_on_card: true},
} as unknown as TeamRecognitionSettings;

const examples = [
    {key: 'customer', emoji: 'handshake', name: '고객 중심', description: '고객의 문제에서 시작해요', exists: false},
    {key: 'ownership', emoji: 'rocket', name: '주인의식', description: '먼저 움직여요', exists: false},
    {key: 'collaboration', emoji: 'jigsaw', name: '협업', description: '함께 해내요', exists: true},
];

const badges: StarterBadge[] = [
    {key: 'helper', emoji: 'handshake', name: '든든한 동료', description: '먼저 손을 내밀어 줬어요', exists: false},
    {key: 'solver', emoji: 'hammer_and_wrench', name: '해결사', description: '끝까지 풀어냈어요', exists: false},
];

function element(props: Partial<Props> = {}) {
    return (
        <SetupWizard
            settings={settings}
            channelOptions={[{value: 'ch1', label: '칭찬', detail: '~kudos'}, {value: 'ch2', label: '공지', detail: '~notice'}]}
            onChannelQuery={jest.fn()}
            examples={examples}
            starter={{state: 'ready', badges}}
            renderEmoji={(name) => <i data-emoji={name}/>}
            progress={null}
            onFinish={jest.fn()}
            onLater={jest.fn()}
            onOpenTab={jest.fn()}
            {...props}
        />
    );
}

describe('SetupWizard', () => {
    let ui: ReturnType<typeof mountUI>;
    afterEach(() => ui?.unmount());

    const press = (name: string) => act(() => {
        const button = ui.buttonNamed(name);
        if (!button) {
            throw new Error(`no button named ${name}: ${Array.from(ui.container.querySelectorAll('button')).map((b) => b.textContent).join(' | ')}`);
        }
        button.click();
    });
    const heading = () => ui.container.querySelector('h3')?.textContent;
    const step = () => ui.container.querySelector('.RecognitionAdmin__setupStep')?.textContent;
    const pickChannel = (label: string) => act(() => {
        const option = Array.from(ui.container.querySelectorAll('[role="option"]')).find((o) => o.textContent?.startsWith(label)) as HTMLElement;
        option.click();
    });
    const check = (label: string) => act(() => {
        const box = Array.from(ui.container.querySelectorAll('label')).find((l) => l.textContent?.includes(label))?.querySelector('input') as HTMLInputElement;
        box.click();
    });

    test('starts at the channel, the first of five steps', () => {
        ui = mountUI(element());
        expect(ui.container.querySelector('h2')?.textContent).toBe('칭찬 시작하기');
        expect(heading()).toBe('공개 칭찬을 어느 채널에 올릴까요?');
        expect(step()).toBe('1 / 5칭찬 채널');
        expect(ui.buttonNamed('다음')?.disabled).toBe(true);
        expect(ui.buttonNamed('이전')).toBeUndefined();

        pickChannel('칭찬');
        expect(ui.buttonNamed('다음')?.disabled).toBe(false);
    });

    test('walks the five steps and hands over what was chosen', () => {
        const onFinish = jest.fn();
        ui = mountUI(element({onFinish}));
        pickChannel('칭찬');
        press('다음');

        expect(heading()).toBe('어떤 가치를 칭찬에 붙일까요?');
        expect(step()).toBe('2 / 5회사 가치');
        const boxes = Array.from(ui.container.querySelectorAll('input[type="checkbox"]')) as HTMLInputElement[];
        expect(boxes.map((b) => [b.checked, b.disabled])).toEqual([[true, false], [true, false], [false, true]]);
        expect(ui.container.textContent).toContain('이미 있어요');
        check('주인의식');
        press('다음');

        expect(heading()).toBe('포인트를 쓸까요?');
        const radios = Array.from(ui.container.querySelectorAll('input[type="radio"]')) as HTMLInputElement[];
        expect(radios.map((r) => r.checked)).toEqual([true, false]);
        act(() => radios[1].click());
        expect(ui.container.textContent).toContain('한 달 한도와 원화 가치는 설정 탭에서 정해요');
        press('다음');

        expect(heading()).toBe('기본 배지를 더할까요?');
        expect(ui.container.textContent).toContain('든든한 동료');
        expect(ui.container.textContent).toContain('기본 배지 2개 더하기');
        press('다음');

        expect(heading()).toBe('이대로 저장할까요?');
        expect(step()).toBe('5 / 5확인');
        const rows = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupRow')).map((r) => r.textContent);
        expect(rows).toEqual(['칭찬 채널칭찬에 올리기', '회사 가치1개 더하기: 고객 중심', '포인트쓰기', '배지기본 배지 2개 더하기']);

        press('설정 마치기');
        expect(onFinish).toHaveBeenCalledWith({
            channel: {id: 'ch1', label: '칭찬'},
            values: [{key: 'customer', emoji: 'handshake', name: '고객 중심', description: '고객의 문제에서 시작해요'}],
            points: true,
            badges: true,
        });
    });

    test('a skipped step is left for later', () => {
        const onFinish = jest.fn();
        ui = mountUI(element({onFinish}));
        for (let i = 0; i < 4; i++) {
            press('건너뛰기');
        }
        const rows = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupRow')).map((r) => r.textContent);
        expect(rows).toEqual(['칭찬 채널나중에', '회사 가치나중에', '포인트나중에', '배지나중에']);
        press('설정 마치기');
        expect(onFinish).toHaveBeenCalledWith({channel: null, values: [], points: null, badges: false});
    });

    test('going back keeps what was chosen', () => {
        ui = mountUI(element());
        pickChannel('공지');
        press('다음');
        check('고객 중심');
        press('이전');
        expect(heading()).toBe('공개 칭찬을 어느 채널에 올릴까요?');
        expect((ui.container.querySelector('[role="combobox"]') as HTMLInputElement).value).toBe('공지');
        press('다음');
        const boxes = Array.from(ui.container.querySelectorAll('input[type="checkbox"]')) as HTMLInputElement[];
        expect(boxes[0].checked).toBe(false);
    });

    test('closes without saving', () => {
        const onLater = jest.fn();
        const onFinish = jest.fn();
        ui = mountUI(element({onLater, onFinish}));
        press('나중에 하기');
        expect(onLater).toHaveBeenCalledTimes(1);
        expect(onFinish).not.toHaveBeenCalled();
    });

    test('says when the starter badges are already there, or could not be read', () => {
        ui = mountUI(element({starter: {state: 'ready', badges: badges.map((b) => ({...b, exists: true}))}}));
        for (let i = 0; i < 3; i++) {
            press('건너뛰기');
        }
        expect(ui.container.textContent).toContain('기본 배지가 이미 있어요.');
        expect(ui.container.querySelector('input[type="checkbox"]')).toBeNull();
        ui.unmount();

        ui = mountUI(element({starter: {state: 'failed', badges: []}}));
        for (let i = 0; i < 3; i++) {
            press('건너뛰기');
        }
        expect(ui.container.textContent).toContain('배지를 불러오지 못했어요.');
        expect(ui.buttonNamed('다음')?.disabled).toBe(true);
    });

    const toConfirm = (props: Partial<Props>) => {
        ui = mountUI(element(props));
        pickChannel('칭찬');
        for (let i = 0; i < 4; i++) {
            press('다음');
        }
    };

    test('shows each line being saved, and what failed with a way to try again', () => {
        const onFinish = jest.fn();
        toConfirm({onFinish});
        const saving: SetupProgress = {settings: 'done', values: 'saving', badges: 'idle'};
        ui.show(element({onFinish, progress: saving}));
        const states = () => Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupRow')).map((r) => r.querySelector('.RecognitionAdmin__setupState')?.textContent ?? '');
        expect(states()).toEqual(['저장했어요', '저장 중…', '저장했어요', '']);
        expect(ui.buttonNamed('저장 중…')?.disabled).toBe(true);
        expect(ui.buttonNamed('이전')).toBeUndefined();

        ui.show(element({onFinish, progress: {settings: 'done', values: 'failed', badges: 'done'}}));
        expect(states()).toEqual(['저장했어요', '저장하지 못했어요', '저장했어요', '저장했어요']);
        expect(ui.container.querySelector('[role="alert"]')?.textContent).toBe('저장하지 못한 것이 있어요. 된 것은 그대로 있어요.');
        press('안 된 것 다시 시도');
        expect(onFinish).toHaveBeenCalledTimes(1);
    });

    test('after a failure, says why and lets the admin go back and change it', () => {
        const onEdit = jest.fn();
        toConfirm({onEdit});
        ui.show(element({onEdit, progress: {settings: 'failed', values: 'done', badges: 'done'}, problems: {settings: '이 채널에는 올릴 수 없어요.'}}));
        const rows = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupRow')).map((r) => r.textContent);
        expect(rows[0]).toContain('이 채널에는 올릴 수 없어요.');
        expect(rows[1]).not.toContain('이 채널에는');

        press('이전');
        expect(onEdit).toHaveBeenCalledTimes(1);
        ui.show(element({onEdit, progress: null}));
        expect(heading()).toBe('기본 배지를 더할까요?');
    });

    test('says what the Next button waits for', () => {
        ui = mountUI(element());
        const hint = '채널을 고르면 다음으로 갈 수 있어요.';
        expect(ui.container.textContent).toContain(hint);
        pickChannel('칭찬');
        expect(ui.container.textContent).not.toContain(hint);
    });

    test('marks a badge that is already there in words', () => {
        ui = mountUI(element({starter: {state: 'ready', badges: [{...badges[0], exists: true}, badges[1]]}}));
        for (let i = 0; i < 3; i++) {
            press('건너뛰기');
        }
        const items = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupBadge')).map((b) => b.textContent);
        expect(items[0]).toContain('이미 있어요');
        expect(items[1]).not.toContain('이미 있어요');
    });

    test('says so when the example values are all there', () => {
        toConfirm({examples: examples.map((e) => ({...e, exists: true}))});
        const rows = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupRow')).map((r) => r.textContent);
        expect(rows[1]).toBe('회사 가치예시 가치가 이미 모두 있어요.');
    });

    test('announces each line as it is saved', () => {
        toConfirm({});
        const states = Array.from(ui.container.querySelectorAll('.RecognitionAdmin__setupState'));
        expect(states).toHaveLength(4);
        expect(states.every((s) => s.getAttribute('aria-live') === 'polite')).toBe(true);
        expect(ui.container.querySelector('.RecognitionAdmin__setupActions')?.hasAttribute('aria-live')).toBe(false);
    });

    test('ends with what to do next', () => {
        const onOpenTab = jest.fn();
        toConfirm({onOpenTab});
        ui.show(element({onOpenTab, progress: {settings: 'done', values: 'done', badges: 'done'}}));
        expect(heading()).toBe('설정을 마쳤어요');
        expect(ui.container.textContent).toContain('/칭찬 @이름 내용');
        press('시상 만들기');
        expect(onOpenTab).toHaveBeenLastCalledWith('awards');
        press('칭찬 관리로 가기');
        expect(onOpenTab).toHaveBeenLastCalledWith('settings');
    });

    test('moves focus to the question of each step', () => {
        ui = mountUI(element());
        press('건너뛰기');
        expect(document.activeElement?.textContent).toBe('어떤 가치를 칭찬에 붙일까요?');
    });

    test('reads in English', () => {
        const html = render(element(), 'en');
        expect(html).toContain('Set up recognition');
        expect(html).toContain('Which channel should public recognitions go to?');
        expect(html).toContain('Do this later');
    });
});
