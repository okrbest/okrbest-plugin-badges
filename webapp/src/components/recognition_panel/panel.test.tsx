import React, {act} from 'react';

import {Panel} from './panel';

import {render} from '../recognition_admin/test_utils';
import {mountUI} from '../recognition_card/test_mount';

describe('recognition panel', () => {
    test('keeps only the tabs in the header and the compose button in a footer below the tab', () => {
        const html = render(
            <Panel
                tab='received'
                showDepartment={true}
                onSelect={jest.fn()}
                onCompose={jest.fn()}
            >
                <p id='content'/>
            </Panel>,
        );
        expect(html).toMatch(/^<div class="RecognitionPanel"><div class="RecognitionPanel__header"><div class="RecognitionPanel__tabs" role="tablist"[^>]*>(<button[^>]*role="tab"[^>]*>[^<]*<\/button>){5}<\/div><\/div><div class="RecognitionPanel__body"/);
        expect(html).toContain('우리 부서');
        expect(html).toMatch(/<\/div><div class="RecognitionPanel__footer"><button type="button" class="RecognitionPanel__compose"><i class="icon icon-star-outline" aria-hidden="true"><\/i>칭찬하기<\/button><\/div><\/div>$/);
    });

    test('shows the selected tab content in its tab panel', () => {
        const html = render(
            <Panel
                tab='received'
                onSelect={jest.fn()}
                onCompose={jest.fn()}
            >
                <p id='content'/>
            </Panel>,
        );
        expect(html).toContain('<div class="RecognitionPanel__body" role="tabpanel" id="rr-panel-tabpanel" aria-labelledby="rr-panel-tab-received"><p id="content"></p></div>');
    });

    test('compose opens the recognition dialog', () => {
        const onCompose = jest.fn();
        const ui = mountUI(
            <Panel
                tab='badges'
                onSelect={jest.fn()}
                onCompose={onCompose}
            />,
        );
        act(() => ui.buttonNamed('칭찬하기')?.click());
        expect(onCompose).toHaveBeenCalledTimes(1);
        ui.unmount();
    });
});
