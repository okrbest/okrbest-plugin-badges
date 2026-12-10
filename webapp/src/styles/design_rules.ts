// Style rules from OKR.BEST DESIGN.md (9aa6b4e280), written down in
// specs/011-design-alignment/contracts/style-rules.md and spec-docs/design.md.
// design_scan.test.ts runs them over every plugin stylesheet, so `make test` fails on a breach.

export type RuleName =
    | 'no-hex'
    | 'no-important'
    | 'no-uppercase'
    | 'no-letter-spacing'
    | 'font-size'
    | 'font-weight'
    | 'line-height'
    | 'radius'
    | 'spacing'
    | 'token-fallback'
    | 'theme-rgb'
    | 'border-opacity'
    | 'shadow-hairline'
    | 'transition';

export type Violation = {file: string; line: number; rule: RuleName; text: string};

type Mark = 'icon' | 'pill' | 'grid-exception';

type Declaration = {line: number; property: string; value: string; marks: Set<Mark>; text: string};

const TYPE_STEPS = [12, 13, 15, 18, 22, 28];
const ICON_SIZES = [14, 16, 20, 24];

// 24 is the subtitle step: 18px at a ratio of at least 1.25 (DESIGN.md 4.2).
const LINE_HEIGHTS = [16, 18, 20, 22, 24, 28, 30];
const WEIGHTS = ['400', '500', '600', '700', 'inherit'];
const RADII = [0, 2, 4, 6, 8, 12, 16];
const GRID_EXCEPTIONS = [6, 10, 14];
const DURATIONS = ['80ms', '160ms'];
const BORDER_OPACITIES = ['0.08', '0.12', '0.16'];
const HAIRLINE = '0 0 0 1px rgba(var(--center-channel-color-rgb), 0.13)';

// Registered values of the OKR.BEST tokens (DESIGN.md 2.5, 3, 5); a fallback must equal them.
const TOKEN_VALUES: Record<string, string> = {
    '--okr-space-1': '4px',
    '--okr-space-2': '8px',
    '--okr-space-3': '12px',
    '--okr-space-4': '16px',
    '--okr-space-5': '20px',
    '--okr-space-6': '24px',
    '--okr-space-7': '32px',
    '--okr-icon-inline': '14px',
    '--okr-icon-aux': '16px',
    '--okr-icon-main': '20px',
    '--okr-icon-rail': '24px',
    '--okr-target-s': '24px',
    '--okr-target-m': '28px',
    '--okr-target-l': '32px',
    '--okr-row-sidebar': '28px',
    '--okr-row-menu': '28px',
    '--okr-row-input': '28px',
    '--okr-radius-ms': '6px',
    '--okr-anim-fast': '80ms',
    '--okr-anim-base': '160ms',
    '--okr-ease-out': 'cubic-bezier(0.36, 0.19, 0.29, 1)',
    '--okr-ease-spring': 'cubic-bezier(0.34, 1.56, 0.64, 1)',
    '--radius-xs': '2px',
    '--radius-s': '4px',
    '--radius-m': '8px',
    '--radius-l': '12px',
    '--radius-xl': '16px',
    '--radius-full': '50%',
};

const px = (value: string) => {
    const m = (/^(-?\d+(?:\.\d+)?)px$/).exec(value);
    return m ? Number(m[1]) : null;
};

// Splits on separators that are outside parentheses.
function splitTop(value: string, separator: ' ' | ','): string[] {
    const parts: string[] = [];
    let depth = 0;
    let current = '';
    for (const ch of value) {
        if (ch === '(') {
            depth++;
        } else if (ch === ')') {
            depth--;
        }
        if (depth === 0 && (separator === ' ' ? (/\s/).test(ch) : ch === ',')) {
            if (current.trim()) {
                parts.push(current.trim());
            }
            current = '';
        } else {
            current += ch;
        }
    }
    if (current.trim()) {
        parts.push(current.trim());
    }
    return parts;
}

// Removes function calls (var, calc, …) so only literal lengths stay.
function withoutFunctions(value: string): string {
    let out = '';
    let depth = 0;
    let word = '';
    for (const ch of value) {
        if (ch === '(') {
            if (depth === 0) {
                out = out.slice(0, out.length - word.length);
            }
            depth++;
        } else if (ch === ')') {
            depth--;
        } else if (depth === 0) {
            out += ch;
            word = (/[\w-]/).test(ch) ? word + ch : '';
        }
    }
    return out;
}

function readDeclarations(source: string): Declaration[] {
    // Block comments become blanks so line numbers stay.
    const text = source.replace(/\/\*[\s\S]*?\*\//g, (c) => c.replace(/[^\n]/g, ' '));
    const lines = text.split('\n');
    const out: Declaration[] = [];
    let pending: {line: number; parts: string[]; marks: Set<Mark>} | null = null;

    const finish = (body: string) => {
        if (!pending) {
            return;
        }
        const whole = [...pending.parts, body].join(' ').replace(/\s+/g, ' ').trim();
        const m = (/^([a-z-]+)\s*:\s*([\s\S]*)$/).exec(whole);
        if (m) {
            out.push({line: pending.line, property: m[1], value: m[2].trim(), marks: pending.marks, text: whole + ';'});
        }
        pending = null;
    };

    lines.forEach((raw, i) => {
        const commentAt = raw.indexOf('//');
        const code = commentAt >= 0 ? raw.slice(0, commentAt) : raw;
        const comment = commentAt >= 0 ? raw.slice(commentAt + 2) : '';
        let rest = code;
        while (rest.trim()) {
            if (!pending) {
                const trimmed = rest.trim();
                if (!(/^[a-z-]+\s*:/).test(trimmed)) {
                    // A selector, an at-rule, a SCSS variable or a closing brace.
                    const brace = trimmed.search(/[{}]/);
                    rest = brace >= 0 ? trimmed.slice(brace + 1) : '';
                    continue;
                }

                // The mark is the first word of the line comment; a reason may follow it.
                const marks = new Set<Mark>();
                const mark = (/^\s*(icon|pill|grid-exception)\b/).exec(comment);
                if (mark) {
                    marks.add(mark[1] as Mark);
                }
                pending = {line: i + 1, parts: [], marks};
            }
            const end = rest.search(/[;{}]/);
            if (end < 0) {
                pending!.parts.push(rest);
                rest = '';
            } else if (rest[end] === '{') {
                // It was a selector such as `a:hover {`.
                pending = null;
                rest = rest.slice(end + 1);
            } else {
                finish(rest.slice(0, end));
                rest = rest.slice(end + 1);
            }
        }
    });
    return out;
}

function fontSizeOk(d: Declaration) {
    if (d.value === 'inherit') {
        return true;
    }
    const n = px(d.value);
    return n !== null && (TYPE_STEPS.includes(n) || (d.marks.has('icon') && ICON_SIZES.includes(n)));
}

function lineHeightOk(d: Declaration) {
    if (d.value === 'normal' || d.value === 'inherit' || (/^\d+(\.\d+)?$/).test(d.value)) {
        return true;
    }
    const n = px(d.value);
    return n !== null && (LINE_HEIGHTS.includes(n) || (d.marks.has('icon') && ICON_SIZES.includes(n)));
}

function radiusOk(d: Declaration) {
    if (d.marks.has('pill')) {
        return true;
    }
    return splitTop(d.value, ' ').every((part) => {
        if (part === '0' || part === '50%' || part === '9999px' || part === 'inherit') {
            return true;
        }
        if ((/^var\(\s*--(radius-(xs|s|m|l|xl|full)|okr-radius-ms)\b/).test(part)) {
            return true;
        }
        const n = px(part);
        return n !== null && RADII.includes(n);
    });
}

function spacingOk(d: Declaration) {
    const literals = withoutFunctions(d.value).match(/-?\d+(?:\.\d+)?px\b/g) || [];
    return literals.every((literal) => {
        const n = Math.abs(px(literal)!);
        if (n <= 2 || n % 4 === 0) {
            return true;
        }
        return d.marks.has('grid-exception') && GRID_EXCEPTIONS.includes(n);
    });
}

function tokenFallbackOk(d: Declaration) {
    const re = /var\(\s*(--[a-z0-9-]+)\s*(?:,\s*((?:[^()]|\([^()]*\))*))?\)/g;
    for (let m = re.exec(d.value); m; m = re.exec(d.value)) {
        const [, name, fallback] = m;
        const registered = TOKEN_VALUES[name];
        if (name.startsWith('--okr-') && fallback === undefined) {
            return false;
        }
        if (registered !== undefined && fallback !== undefined &&
            fallback.replace(/\s+/g, ' ').trim() !== registered) {
            return false;
        }
    }
    return true;
}

function themeRgbOk(d: Declaration) {
    const re = /rgba?\(\s*var\(\s*(--[a-z0-9-]+)/g;
    for (let m = re.exec(d.value); m; m = re.exec(d.value)) {
        const name = m[1];
        const triple = name.endsWith('-rgb') && name !== '--link-color-rgb';
        if (!triple && !name.startsWith('--semantic-color-')) {
            return false;
        }
    }
    return true;
}

function borderOpacityOk(d: Declaration) {
    const re = /rgba\(\s*var\(\s*--center-channel-color-rgb\s*\)\s*,\s*([\d.]+)\s*\)/g;
    for (let m = re.exec(d.value); m; m = re.exec(d.value)) {
        if (!BORDER_OPACITIES.includes(m[1])) {
            return false;
        }
    }
    return true;
}

function transitionOk(d: Declaration) {
    if (d.value === 'none') {
        return true;
    }
    return splitTop(d.value, ',').every((part) => {
        const words = splitTop(part, ' ');
        if (words.includes('all')) {
            return false;
        }
        const times = withoutFunctions(part).match(/\b\d+(?:\.\d+)?m?s\b/g) || [];
        return times.every((t) => DURATIONS.includes(t));
    });
}

export function checkScss(source: string, file: string): Violation[] {
    const violations: Violation[] = [];
    for (const d of readDeclarations(source)) {
        const report = (rule: RuleName) => violations.push({file, line: d.line, rule, text: d.text});
        const p = d.property;

        if ((/#[0-9a-fA-F]{3,8}\b/).test(d.value)) {
            report('no-hex');
        }
        if (d.value.includes('!important')) {
            report('no-important');
        }
        if (p === 'text-transform' && d.value.includes('uppercase')) {
            report('no-uppercase');
        }
        if (p === 'letter-spacing' && !['0', '0px', 'normal'].includes(d.value)) {
            report('no-letter-spacing');
        }
        if (p === 'font-size' && !fontSizeOk(d)) {
            report('font-size');
        }
        if (p === 'font-weight' && !WEIGHTS.includes(d.value)) {
            report('font-weight');
        }
        if (p === 'line-height' && !lineHeightOk(d)) {
            report('line-height');
        }
        if ((/^border(-[a-z]+)*-radius$/).test(p) && !radiusOk(d)) {
            report('radius');
        }
        if ((/^(margin|padding)(-[a-z]+)?$|^(row-|column-)?gap$/).test(p) && !spacingOk(d)) {
            report('spacing');
        }
        if (!tokenFallbackOk(d)) {
            report('token-fallback');
        }
        if (!themeRgbOk(d)) {
            report('theme-rgb');
        }
        if ((/^(border|outline)/).test(p) && !p.endsWith('radius') && !borderOpacityOk(d)) {
            report('border-opacity');
        }
        if (p === 'box-shadow' && !['none', 'inherit'].includes(d.value) && !d.value.includes(HAIRLINE)) {
            report('shadow-hairline');
        }
        if ((/^(transition|animation)(-duration)?$/).test(p) && !transitionOk(d)) {
            report('transition');
        }
    }
    return violations;
}
