import {OFF, checkState, recordState, stateCount, sweep} from './sweep';

// The sweep has to find what it is there to find (specs/032-accessibility FR-001).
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

    test('finds nothing in sound markup', async () => {
        expect(await rules('<ul><li><button type="button" aria-label="닫기"><svg aria-hidden="true"></svg></button></li></ul><label>이름 <input type="text"></label>')).toEqual([]);
    });

    test('checks each recorded state once and then forgets them', async () => {
        await sweep();
        recordState('<img src="a.png">');
        recordState('<img src="a.png">');
        recordState('   ');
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
