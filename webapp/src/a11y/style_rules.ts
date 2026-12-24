import * as sass from 'sass';

// What the stylesheets owe to keyboard users and to people who turn motion off
// (OKR.BEST DESIGN.md 9.1 and 9.2, specs/032-accessibility FR-003). The rules read the
// compiled CSS, so nesting and `&` are already resolved.

export type CssRule = {selector: string; media: string; declarations: Record<string, string>};

// readCss turns compiled CSS into flat rules. It knows @media and plain rules, which is all
// the plugin's stylesheets compile to; @keyframes blocks are skipped.
export function readCss(css: string): CssRule[] {
    const rules: CssRule[] = [];
    const text = css.replace(/\/\*[\s\S]*?\*\//g, '');
    let i = 0;
    const block = (media: string, end: number) => {
        while (i < end) {
            const open = text.indexOf('{', i);
            if (open === -1 || open >= end) {
                i = end;
                return;
            }
            const head = text.slice(i, open).trim();
            let depth = 1;
            let close = open + 1;
            while (depth > 0 && close < text.length) {
                if (text[close] === '{') {
                    depth++;
                } else if (text[close] === '}') {
                    depth--;
                }
                close++;
            }
            if (head.startsWith('@media')) {
                i = open + 1;
                block(head.slice('@media'.length).trim(), close - 1);
            } else if (!head.startsWith('@')) {
                const declarations: Record<string, string> = {};
                for (const line of text.slice(open + 1, close - 1).split(';')) {
                    const colon = line.indexOf(':');
                    if (colon > 0) {
                        declarations[line.slice(0, colon).trim()] = line.slice(colon + 1).trim();
                    }
                }
                for (const selector of head.split(',')) {
                    rules.push({selector: selector.replace(/\s+/g, ' ').trim(), media, declarations});
                }
            }
            i = close;
        }
    };
    block('', text.length);
    return rules;
}

export function compile(scss: string): CssRule[] {
    return readCss(sass.compileString(scss).css);
}

const moves = (value: string | undefined) => value !== undefined && value !== 'none' && !(/^0s?\b/).test(value);

// motionLeftOn lists the selectors that move and are not stilled when the reader asks for less
// motion.
export function motionLeftOn(rules: CssRule[]): string[] {
    const stilled = (selector: string, property: 'transition' | 'animation') => rules.some((r) =>
        r.media.includes('prefers-reduced-motion') && r.selector === selector && r.declarations[property] === 'none');
    const left: string[] = [];
    for (const r of rules) {
        if (r.media.includes('prefers-reduced-motion')) {
            continue;
        }
        for (const property of ['transition', 'animation'] as const) {
            if (moves(r.declarations[property]) && !stilled(r.selector, property)) {
                left.push(`${r.selector} ${property}`);
            }
        }
    }
    return left;
}

// hiddenFocus lists the selectors that take the focus outline away.
export function hiddenFocus(rules: CssRule[]): string[] {
    return rules.
        filter((r) => ['none', '0'].includes(r.declarations.outline) || r.declarations['outline-style'] === 'none' || r.declarations['outline-width'] === '0').
        map((r) => r.selector);
}
