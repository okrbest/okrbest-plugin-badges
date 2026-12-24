import React, {act} from 'react';

import type {PanelTab} from 'types/general';

import {PanelTabs, tabPanelId} from './panel_tabs';

import {mountUI} from '../recognition_card/test_mount';

function mountTabs(tab: PanelTab = 'all', showDepartment = false, showPoints = false, showRewards = false) {
    const onSelect = jest.fn();
    const ui = mountUI(
        <>
            <PanelTabs
                tab={tab}
                showDepartment={showDepartment}
                showPoints={showPoints}
                showRewards={showRewards}
                onSelect={onSelect}
            />
            <div
                role='tabpanel'
                id={tabPanelId}
            />
        </>,
    );
    const tabs = () => Array.from(ui.container.querySelectorAll<HTMLButtonElement>('[role="tab"]'));
    return {...ui, onSelect, tabs};
}

function press(el: Element, key: string) {
    act(() => {
        el.dispatchEvent(new KeyboardEvent('keydown', {key, bubbles: true}));
    });
}

describe('recognition panel tabs', () => {
    test('are five tabs in order, in a named tab list', () => {
        const {container, tabs, unmount} = mountTabs();
        const list = container.querySelector('[role="tablist"]');
        expect(list?.getAttribute('aria-label')).toBe('칭찬 보기');
        expect(tabs().map((t) => t.textContent)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '배지']);
        unmount();
    });

    test('show my team second when the viewer has a unit', () => {
        const {tabs, onSelect, unmount} = mountTabs('all', true);
        expect(tabs().map((t) => t.textContent)).toEqual(['전체', '우리 부서', '받은 칭찬', '보낸 칭찬', '피드백', '배지']);
        expect(tabs()[1].id).toBe('rr-panel-tab-department');
        tabs()[0].focus();
        press(tabs()[0], 'End');
        expect(document.activeElement).toBe(tabs()[5]);
        act(() => tabs()[1].click());
        expect(onSelect).toHaveBeenCalledWith('department');
        unmount();
    });

    test('show points before badges when the team has points on', () => {
        const {tabs, onSelect, unmount} = mountTabs('all', true, true);
        expect(tabs().map((t) => t.textContent)).toEqual(['전체', '우리 부서', '받은 칭찬', '보낸 칭찬', '피드백', '포인트', '배지']);
        expect(tabs()[5].id).toBe('rr-panel-tab-points');
        act(() => tabs()[5].click());
        expect(onSelect).toHaveBeenCalledWith('points');
        unmount();
    });

    test('show rewards after points (specs/018-reward-redemption/contracts/ui.md §1)', () => {
        const {tabs, onSelect, unmount} = mountTabs('all', false, true, true);
        expect(tabs().map((t) => t.textContent)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '포인트', '리워드', '배지']);
        expect(tabs()[5].id).toBe('rr-panel-tab-rewards');
        act(() => tabs()[5].click());
        expect(onSelect).toHaveBeenCalledWith('rewards');
        unmount();
    });

    test('show rewards alone when points are off but requests are open', () => {
        const {tabs, unmount} = mountTabs('all', false, false, true);
        expect(tabs().map((t) => t.textContent)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '리워드', '배지']);
        unmount();
    });

    test('mark the selected tab, and only it takes Tab focus', () => {
        const {tabs, unmount} = mountTabs('sent');
        expect(tabs().map((t) => t.getAttribute('aria-selected'))).toEqual(['false', 'false', 'true', 'false', 'false']);
        expect(tabs().map((t) => t.tabIndex)).toEqual([-1, -1, 0, -1, -1]);
        expect(tabs()[2].getAttribute('aria-controls')).toBe('rr-panel-tabpanel');
        expect(tabs()[2].id).toBe('rr-panel-tab-sent');
        unmount();
    });

    test('arrows move focus around the tabs, Home and End to the ends', () => {
        const {tabs, unmount} = mountTabs('all');
        tabs()[0].focus();
        press(tabs()[0], 'ArrowRight');
        expect(document.activeElement).toBe(tabs()[1]);
        press(tabs()[1], 'ArrowLeft');
        press(tabs()[0], 'ArrowLeft');
        expect(document.activeElement).toBe(tabs()[4]);
        press(tabs()[4], 'ArrowRight');
        expect(document.activeElement).toBe(tabs()[0]);
        press(tabs()[0], 'End');
        expect(document.activeElement).toBe(tabs()[4]);
        press(tabs()[4], 'Home');
        expect(document.activeElement).toBe(tabs()[0]);
        unmount();
    });

    test('clicking another tab selects it; the selected tab does nothing', () => {
        const {tabs, onSelect, unmount} = mountTabs('all');
        act(() => tabs()[0].click());
        expect(onSelect).not.toHaveBeenCalled();
        act(() => tabs()[4].click());
        expect(onSelect).toHaveBeenCalledWith('badges');
        act(() => tabs()[3].click());
        expect(onSelect).toHaveBeenLastCalledWith('feedback');
        act(() => tabs()[1].click());
        expect(onSelect).toHaveBeenLastCalledWith('received');
        unmount();
    });

    // specs/023-award-programs/contracts/ui.md §5
    test('show the awards before the points and rewards', () => {
        const ui = mountUI(
            <>
                <PanelTabs
                    tab='awards'
                    showPoints={true}
                    showRewards={true}
                    showAwards={true}
                    onSelect={jest.fn()}
                />
                <div
                    role='tabpanel'
                    id={tabPanelId}
                />
            </>,
        );
        const tabs = Array.from(ui.container.querySelectorAll('[role="tab"]'));
        expect(tabs.map((t) => t.textContent)).toEqual(['전체', '받은 칭찬', '보낸 칭찬', '피드백', '시상', '포인트', '리워드', '배지']);
        expect(tabs[4].getAttribute('aria-selected')).toBe('true');
        ui.unmount();
    });
});
