import {filenameFrom, saveFile} from './download';

describe('file names', () => {
    test('come from the answer, or are the one given', () => {
        expect(filenameFrom('attachment; filename="rewards-payouts-dev-2026-11.csv"', 'x.csv')).toBe('rewards-payouts-dev-2026-11.csv');
        expect(filenameFrom('attachment; filename=plain.csv', 'x.csv')).toBe('plain.csv');
        expect(filenameFrom('attachment', 'x.csv')).toBe('x.csv');
        expect(filenameFrom(null, 'x.csv')).toBe('x.csv');
    });
});

describe('saving a file', () => {
    const create = jest.fn();
    const revoke = jest.fn();
    beforeEach(() => {
        jest.useFakeTimers();
        create.mockReset().mockReturnValue('blob:one');
        revoke.mockReset();
        Object.assign(URL, {createObjectURL: create, revokeObjectURL: revoke});
    });
    afterEach(() => jest.useRealTimers());

    test('clicks a temporary link to the same bytes, then lets the address go', () => {
        const clicked: Array<[string, string]> = [];
        const click = jest.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(function click(this: HTMLAnchorElement) {
            clicked.push([this.getAttribute('href') ?? '', this.download]);
        });
        const blob = new Blob([new Uint8Array([0xef, 0xbb, 0xbf, 0x61])]);

        saveFile(blob, 'a.csv');

        expect(clicked).toEqual([['blob:one', 'a.csv']]);
        expect(create.mock.calls[0][0]).toBe(blob);
        expect(document.querySelector('a[download]')).toBeNull();
        expect(revoke).not.toHaveBeenCalled();
        jest.runAllTimers();
        expect(revoke).toHaveBeenCalledWith('blob:one');
        click.mockRestore();
    });
});
