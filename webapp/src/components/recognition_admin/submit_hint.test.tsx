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

    test('every dialog that turns its submit button off for what is typed shows the hint and marks what is required', () => {
        const dir = __dirname;
        const offByInput = fs.readdirSync(dir).
            filter((f) => f.endsWith('.tsx') && !f.includes('.test.')).
            filter((f) => (/disabled=\{(invalid \|\||sending \|\| !amountOk)/).test(fs.readFileSync(path.join(dir, f), 'utf8')));
        expect(offByInput.sort()).toEqual(['adjust_dialog.tsx', 'award_modal.tsx', 'reward_modal.tsx', 'value_modal.tsx']);
        for (const f of offByInput) {
            const text = fs.readFileSync(path.join(dir, f), 'utf8');
            expect([f, text.includes('<SubmitHint')]).toEqual([f, true]);
            expect([f, text.includes('aria-describedby={submitHintFor(')]).toEqual([f, true]);
            expect([f, (/aria-required/).test(text)]).toEqual([f, true]);
        }
    });
});
