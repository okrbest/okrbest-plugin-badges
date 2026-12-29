import fs from 'fs';
import path from 'path';

import React from 'react';

import {SubmitHint, submitHintID} from './submit_hint';
import {render} from './test_utils';

// A submit button that is off says what it waits for (specs/034-a11y-followup FR-005).
describe('SubmitHint', () => {
    test('says what the button waits for while the form cannot be sent, and nothing otherwise', () => {
        const html = render(
            <SubmitHint
                form='value'
                show={true}
            />,
        );
        expect(html).toBe(`<p id="${submitHintID('value')}" class="RecognitionAdmin__help RecognitionAdmin__submitHint">필수 항목을 채우고 표시된 오류를 고치면 버튼을 누를 수 있어요.</p>`);
        expect(render(
            <SubmitHint
                form='value'
                show={false}
            />,
        )).toBe('');
        expect(render(
            <SubmitHint
                form='value'
                show={true}
            />, 'en',
        )).toContain('Fill in the required fields and fix the errors shown to use this button.');
    });

    // The dialogs whose submit button is off until something is typed or chosen. Two more
    // (choosing winners, the CSV import) wait for something else and say so in their own
    // words on the screen.
    test('the dialogs that turn their submit button off for what is typed show the hint', () => {
        const withHint = [
            'recognition_admin/adjust_dialog.tsx', 'recognition_admin/award_modal.tsx', 'recognition_admin/reward_modal.tsx',
            'recognition_admin/value_modal.tsx', 'recognition_admin/redemptions_tab.tsx', 'awards/vote_dialog.tsx',
        ];
        for (const f of withHint) {
            const text = fs.readFileSync(path.join(__dirname, '..', f), 'utf8');
            expect([f, text.includes('<SubmitHint')]).toEqual([f, true]);
            expect([f, text.includes('aria-describedby={submitHintFor(')]).toEqual([f, true]);
        }
        for (const f of withHint.slice(0, 5)) {
            expect([f, (/aria-required/).test(fs.readFileSync(path.join(__dirname, '..', f), 'utf8'))]).toEqual([f, true]);
        }
    });
});
