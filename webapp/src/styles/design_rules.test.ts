import {checkScss} from './design_rules';

// Rules as specs/011-design-alignment/contracts/style-rules.md writes them.
const rulesOf = (source: string) => checkScss(source, 'x.scss').map((v) => v.rule);
const block = (body: string) => `.A {\n${body}\n}\n`;

describe('checkScss', () => {
    test('passes a declaration block that keeps to the design', () => {
        expect(checkScss(block([
            '    display: flex;',
            '    gap: 8px;',
            '    padding: 12px 16px;',
            '    font-size: 15px;',
            '    line-height: 22px;',
            '    font-weight: 700;',
            '    border: 1px solid rgba(var(--center-channel-color-rgb), 0.12);',
            '    border-radius: 8px;',
            '    color: rgba(var(--center-channel-color-rgb), 0.72);',
            '    transition: background-color 80ms linear;',
        ].join('\n')), 'x.scss')).toEqual([]);
    });

    test('reports the file, the line and the declaration', () => {
        expect(checkScss('.A {\n    gap: 8px;\n    font-size: 11px;\n}\n', 'a/b.scss')).toEqual([
            {file: 'a/b.scss', line: 3, rule: 'font-size', text: 'font-size: 11px;'},
        ]);
    });

    test('no-hex: a hex color is reported, an id in a selector is not', () => {
        expect(rulesOf(block('    color: #1264a3;'))).toEqual(['no-hex']);
        expect(rulesOf('#badgePlugin #showMoreButton {\n    gap: 4px;\n}\n')).toEqual([]);
    });

    test('no-important', () => {
        expect(rulesOf(block('    gap: 4px !important;'))).toEqual(['no-important']);
    });

    test('no-uppercase and no-letter-spacing', () => {
        expect(rulesOf(block('    text-transform: uppercase;'))).toEqual(['no-uppercase']);
        expect(rulesOf(block('    letter-spacing: 0.6px;'))).toEqual(['no-letter-spacing']);
        expect(rulesOf(block('    letter-spacing: 0;'))).toEqual([]);
    });

    test('font-size: the six steps pass, icon sizes need the icon mark', () => {
        for (const px of [12, 13, 15, 18, 22, 28]) {
            expect(rulesOf(block(`    font-size: ${px}px;`))).toEqual([]);
        }
        for (const px of [10, 11, 14, 16, 20]) {
            expect(rulesOf(block(`    font-size: ${px}px;`))).toEqual(['font-size']);
        }
        expect(rulesOf(block('    font-size: 16px; // icon'))).toEqual([]);
        expect(rulesOf(block('    font-size: 11px; // icon'))).toEqual(['font-size']);
        expect(rulesOf(block('    font-size: 1.2em;'))).toEqual(['font-size']);
        expect(rulesOf(block('    font-size: inherit;'))).toEqual([]);
    });

    test('font-weight', () => {
        expect(rulesOf(block('    font-weight: 600;'))).toEqual([]);
        expect(rulesOf(block('    font-weight: 900;'))).toEqual(['font-weight']);
        expect(rulesOf(block('    font-weight: bold;'))).toEqual(['font-weight']);
    });

    test('line-height', () => {
        expect(rulesOf(block('    line-height: 18px;'))).toEqual([]);
        expect(rulesOf(block('    line-height: 1.4;'))).toEqual([]);
        expect(rulesOf(block('    line-height: 10px;'))).toEqual(['line-height']);
        expect(rulesOf(block('    line-height: 24px;'))).toEqual([]);
        expect(rulesOf(block('    line-height: 26px;'))).toEqual(['line-height']);
        expect(rulesOf(block('    line-height: 24px; // icon'))).toEqual([]);
    });

    test('radius: registered steps, tokens, circles; pills need the pill mark', () => {
        expect(rulesOf(block('    border-radius: 6px;'))).toEqual([]);
        expect(rulesOf(block('    border-radius: 50%;'))).toEqual([]);
        expect(rulesOf(block('    border-radius: var(--radius-m, 8px);'))).toEqual([]);
        expect(rulesOf(block('    border-radius: 8px 8px 0 0;'))).toEqual([]);
        expect(rulesOf(block('    border-radius: 14px;'))).toEqual(['radius']);
        expect(rulesOf(block('    border-radius: 14px; // pill'))).toEqual([]);
        expect(rulesOf(block('    border-top-left-radius: 3px;'))).toEqual(['radius']);
    });

    test('spacing: the 4px grid, registered exceptions only with the mark', () => {
        expect(rulesOf(block('    margin: 0 -8px 1px 2px;'))).toEqual([]);
        expect(rulesOf(block('    padding: 5px;'))).toEqual(['spacing']);
        expect(rulesOf(block('    margin-bottom: 3px;'))).toEqual(['spacing']);
        expect(rulesOf(block('    padding: 0 10px;'))).toEqual(['spacing']);
        expect(rulesOf(block('    padding: 0 10px; // grid-exception'))).toEqual([]);
        expect(rulesOf(block('    padding: 5px; // grid-exception'))).toEqual(['spacing']);
        expect(rulesOf(block('    padding: 6px 16px; // grid-exception: menu row (DESIGN.md 6.6)'))).toEqual([]);
        expect(rulesOf(block('    padding: 6px 16px; // not a grid-exception'))).toEqual(['spacing']);
        expect(rulesOf(block('    margin: 0 auto;'))).toEqual([]);
        expect(rulesOf(block('    gap: var(--okr-space-2, 8px);'))).toEqual([]);
    });

    test('token-fallback: OKR.BEST tokens carry the registered value as a fallback', () => {
        expect(rulesOf(block('    gap: var(--okr-space-2);'))).toEqual(['token-fallback']);
        expect(rulesOf(block('    gap: var(--okr-space-2, 12px);'))).toEqual(['token-fallback']);
        expect(rulesOf(block('    border-radius: var(--okr-radius-ms, 6px);'))).toEqual([]);
        expect(rulesOf(block('    border-radius: var(--radius-m, 4px);'))).toEqual(['token-fallback']);
        expect(rulesOf(block('    transition: opacity var(--okr-anim-base, 160ms) ease;'))).toEqual([]);
    });

    test('theme-rgb: alpha colors need an rgb triple variable', () => {
        expect(rulesOf(block('    color: rgba(var(--center-channel-color), 0.56);'))).toEqual(['theme-rgb']);
        expect(rulesOf(block('    background: rgba(var(--link-color-rgb), 0.08);'))).toEqual(['theme-rgb']);
        expect(rulesOf(block('    color: rgb(var(--semantic-color-danger, 210, 75, 78));'))).toEqual([]);
        expect(rulesOf(block('    background: rgba(var(--button-bg-rgb), 0.14);'))).toEqual([]);
    });

    test('border-opacity: borders use the three registered opacities', () => {
        expect(rulesOf(block('    border: 1px solid rgba(var(--center-channel-color-rgb), 0.16);'))).toEqual([]);
        expect(rulesOf(block('    border-top: 1px solid rgba(var(--center-channel-color-rgb), 0.2);'))).toEqual(['border-opacity']);
        expect(rulesOf(block('    outline: 1px solid rgba(var(--center-channel-color-rgb), 0.3);'))).toEqual(['border-opacity']);
    });

    test('shadow-hairline: shadows carry the 0.13 hairline, read across lines', () => {
        expect(rulesOf(block('    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);'))).toEqual(['shadow-hairline']);
        expect(rulesOf(block([
            '    box-shadow:',
            '        0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13),',
            '        0 8px 24px rgba(0, 0, 0, 0.12);',
        ].join('\n')))).toEqual([]);
        expect(rulesOf(block('    box-shadow: none;'))).toEqual([]);
    });

    test('transition: 80ms, 160ms or the motion tokens; never all', () => {
        expect(rulesOf(block('    transition: background-color 200ms linear;'))).toEqual(['transition']);
        expect(rulesOf(block('    transition: all 80ms linear;'))).toEqual(['transition']);
        expect(rulesOf(block('    transition: none;'))).toEqual([]);
        expect(rulesOf(block('    transition: transform 160ms ease-out, opacity 80ms linear;'))).toEqual([]);
    });

    test('ignores block comments, SCSS variables, nesting and at-rules', () => {
        expect(rulesOf([
            '/* font-size: 11px; */',
            '$gap: 5px;',
            '.A {',
            '    &:hover {',
            '        gap: 4px;',
            '    }',
            '    @media (prefers-reduced-motion: reduce) {',
            '        transition: none;',
            '    }',
            '    .b:not([aria-disabled=\'true\']) {',
            '        padding: 0;',
            '    }',
            '}',
        ].join('\n'))).toEqual([]);
    });

    test('a // inside url() is not a comment, so the next declaration is still read', () => {
        expect(rulesOf(block('    background: url(http://x/a.png);\n    font-size: 11px;'))).toEqual(['font-size']);
        expect(rulesOf(block('    background: url(//cdn/a.png); font-size: 11px;'))).toEqual(['font-size']);
    });

    test('a semicolon inside a string or a one-line at-rule does not swallow a declaration', () => {
        expect(rulesOf(block('    content: \'a;b\';\n    font-size: 11px;'))).toEqual(['font-size']);
        expect(rulesOf(block('    @include x; font-size: 11px;'))).toEqual(['font-size']);
        expect(rulesOf(block('    $g: 4px; font-size: 11px;'))).toEqual(['font-size']);
    });

    test('a /* inside a line comment does not blank the lines below it', () => {
        expect(rulesOf(block('    gap: 4px; // see a/*.scss\n    font-size: 11px;\n    /* x */'))).toEqual(['font-size']);
    });

    test('token-fallback: an --okr- token nested in another fallback is checked', () => {
        expect(rulesOf(block('    padding: var(--x, var(--okr-space-2));'))).toEqual(['token-fallback']);
        expect(rulesOf(block('    padding: var(--x, var(--okr-space-2, 8px));'))).toEqual([]);
    });

    test('shadow-hairline: spacing after commas does not matter', () => {
        expect(rulesOf(block('    box-shadow: 0 0 0 1px rgba(var(--center-channel-color-rgb),0.13), 0 8px 24px rgba(0,0,0,0.12);'))).toEqual([]);
    });

    test('transition: the longhand properties are checked too', () => {
        expect(rulesOf(block('    transition-property: all;'))).toEqual(['transition']);
        expect(rulesOf(block('    transition-delay: 2s;'))).toEqual(['transition']);
        expect(rulesOf(block('    animation-delay: 2s;'))).toEqual(['transition']);
        expect(rulesOf(block('    transition-property: background-color, color;'))).toEqual([]);
        expect(rulesOf(block('    transition-timing-function: var(--okr-ease-out, cubic-bezier(0.36, 0.19, 0.29, 1));'))).toEqual([]);
    });

    test('reads the last declaration of a block that has no semicolon', () => {
        expect(rulesOf('.A {\n    p {\n        margin: 3px\n    }\n}\n')).toEqual(['spacing']);
    });
});
