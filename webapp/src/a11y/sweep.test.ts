import {OFF, checkState, recordState, stateCount, sweep} from './sweep';

// The sweep has to find what it is there to find (specs/032-accessibility FR-001).
const holder = (html: string) => {
    const el = document.createElement('div');
    el.innerHTML = html;
    return el;
};

describe('accessibility sweep', () => {
    const rules = async (html: string) => (await checkState(html)).map((f) => f.rule);

    test('finds a button without a name, an input without a label and a picture without a text', async () => {
        expect(await rules('<button type="button"><svg aria-hidden="true"></svg></button>')).toContain('button-name');
        expect(await rules('<input type="text">')).toContain('label');
        expect(await rules('<img src="a.png">')).toContain('image-alt');
    });

    test('finds a made-up role, a tab outside a tab list and a dialog without a name', async () => {
        expect(await rules('<div role="buton">x</div>')).toContain('aria-roles');
        expect(await rules('<div><button role="tab">x</button></div>')).toContain('aria-required-parent');
        expect(await rules('<div role="dialog"><p>x</p></div>')).toContain('aria-dialog-name');
    });

    // axe answers "cannot tell" for these without a layout engine, so the sweep checks them
    // itself.
    test('finds a name that does not hold the words shown', async () => {
        expect(await rules('<button type="button" aria-label="삭제">취소</button>')).toContain('label-content-name-mismatch');
        expect(await rules('<button type="button" aria-label="이달의 동료 고치기">고치기</button>')).toEqual([]);
        expect(await rules('<button type="button" aria-label="닫기"><span aria-hidden="true">×</span></button>')).toEqual([]);
    });

    test('finds a control inside a hidden part', async () => {
        expect(await rules('<div aria-hidden="true"><button type="button">보기</button></div>')).toContain('aria-hidden-focus');
        expect(await rules('<div aria-hidden="true"><button type="button" tabindex="-1">보기</button><button type="button" disabled>끔</button></div>')).toEqual([]);
    });

    test('finds an id that is pointed at and stands twice', async () => {
        expect(await rules('<p id="h">도움</p><p id="h">말</p><label>이름 <input type="text" aria-describedby="h"></label>')).toContain('duplicate-id-aria');
    });

    test('finds a field with two labels', async () => {
        expect(await rules('<label for="f">이름</label><label>별명 <input id="f" type="text"></label>')).toContain('form-field-multiple-labels');
    });

    test('fails on a rule it cannot judge and has no check of its own for', async () => {
        const {UNSURE} = await import('./sweep');
        expect(Object.keys(UNSURE).sort()).toEqual(['aria-hidden-focus', 'duplicate-id-aria', 'form-field-multiple-labels', 'label-content-name-mismatch']);
        expect(Object.values(UNSURE).every((why) => why.length > 20)).toBe(true);
    });

    test('keeps what only the live page knows: a ticked box', async () => {
        await sweep();
        const box = document.createElement('div');
        box.innerHTML = '<label>고르기 <input type="checkbox"></label>';
        (box.querySelector('input') as HTMLInputElement).checked = true;
        document.body.appendChild(box);
        recordState(document.body);
        box.remove();
        const {recorded} = await import('./sweep');
        expect((recorded()[0].querySelector('input') as HTMLInputElement).checked).toBe(true);
        await sweep();
    });

    test('finds nothing in sound markup', async () => {
        expect(await rules('<ul><li><button type="button" aria-label="닫기"><svg aria-hidden="true"></svg></button></li></ul><label>이름 <input type="text"></label>')).toEqual([]);
    });

    test('checks each recorded state once and then forgets them', async () => {
        await sweep();
        recordState(holder('<img src="a.png">'));
        recordState(holder('<img src="a.png">'));
        recordState(holder('   '));
        expect(stateCount()).toBe(1);
        const found = await sweep();
        expect(found.map((f) => f.rule)).toEqual(['image-alt']);
        expect(stateCount()).toBe(0);
    });

    test('every rule that is off says why', () => {
        expect(Object.keys(OFF).sort()).toEqual(['color-contrast', 'region']);
        expect(Object.values(OFF).every((why) => why.length > 20)).toBe(true);
    });
});
