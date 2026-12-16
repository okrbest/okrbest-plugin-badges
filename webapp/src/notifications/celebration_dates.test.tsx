import React, {act} from 'react';
import {Provider} from 'react-redux';
import {createStore} from 'redux';

import type {CelebrationDates} from 'types/recognition';

import {CelebrationDatesSection, CelebrationDatesView} from './celebration_dates';

import {render} from '../components/recognition_admin/test_utils';
import {deferred, mountUI} from '../components/recognition_card/test_mount';

const mockMine = jest.fn();
jest.mock('client/api', () => ({
    ...jest.requireActual('client/api'),
    __esModule: true,
    default: jest.fn().mockImplementation(() => ({getMyCelebrations: (teamID: string) => mockMine(teamID)})),
}));

// mountUI already provides the Korean messages.
jest.mock('../components/intl_provider_wrapper', () => ({__esModule: true, default: ({children}: {children: unknown}) => children}));

const text = (html: string) => html.replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim();

describe('celebration dates view', () => {
    test('shows both dates in the reader language with a note about mistakes', () => {
        const dates: CelebrationDates = {birthday: {month: 3, day: 14}, hire_date: '2023-05-02'};
        const html = render(<CelebrationDatesView state={{status: 'ready', dates}}/>);
        expect(html).toMatch(/<h4 class="section-min__title"[^>]*>등록된 날짜<\/h4>/);
        expect(text(html)).toContain('생일: 3월 14일');
        expect(text(html)).toContain('입사일: 2023년 5월 2일');
        expect(text(html)).toContain('틀렸다면 인사 담당자에게 알려 주세요.');
        const en = text(render(<CelebrationDatesView state={{status: 'ready', dates}}/>, 'en'));
        expect(en).toContain('Birthday: March 14');
        expect(en).toContain('Hire date: May 2, 2023');
    });

    test('marks a missing date and says when nothing is on file', () => {
        const one = text(render(<CelebrationDatesView state={{status: 'ready', dates: {birthday: null, hire_date: '2023-05-02'}}}/>));
        expect(one).toContain('생일: 등록되지 않음');
        const none = text(render(<CelebrationDatesView state={{status: 'ready', dates: {birthday: null, hire_date: null}}}/>));
        expect(none).toContain('아직 등록되지 않았어요.');
        expect(none).not.toContain('생일:');
        expect(none).toContain('틀렸다면 인사 담당자에게 알려 주세요.');
    });

    test('says when the dates cannot be loaded', () => {
        expect(text(render(<CelebrationDatesView state={{status: 'error'}}/>))).toContain('지금은 불러올 수 없어요.');
        expect(text(render(<CelebrationDatesView state={{status: 'loading'}}/>))).toContain('불러오는 중…');
    });
});

describe('celebration dates section', () => {
    beforeEach(() => mockMine.mockReset());

    const mount = (teamId: string) => mountUI(
        <Provider store={createStore(() => ({entities: {teams: {currentTeamId: teamId}}}))}>
            <CelebrationDatesSection/>
        </Provider>,
    );

    test('reads the own dates of the current team', async () => {
        const answer = deferred<CelebrationDates>();
        mockMine.mockReturnValue(answer.promise);
        const ui = mount('t1');
        expect(mockMine).toHaveBeenCalledWith('t1');
        expect(ui.container.textContent).toContain('불러오는 중…');
        await act(async () => answer.resolve({birthday: {month: 3, day: 14}, hire_date: null}));
        expect(ui.container.textContent).toContain('생일: 3월 14일');
        ui.unmount();
    });

    test('says so when the request fails or there is no team', async () => {
        mockMine.mockRejectedValue(new Error('down'));
        const ui = mount('t1');
        await act(async () => undefined);
        expect(ui.container.textContent).toContain('지금은 불러올 수 없어요.');
        ui.unmount();
        const none = mount('');
        expect(mockMine).toHaveBeenCalledTimes(1);
        expect(none.container.textContent).toContain('지금은 불러올 수 없어요.');
        none.unmount();
    });
});
