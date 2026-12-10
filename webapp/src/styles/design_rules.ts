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

// Blanks out comments, keeping line numbers, and collects each line's `//` comment.
// A `//` or `/*` inside a string or inside parentheses such as url(//cdn/…) is not a comment.
function splitComments(source: string): {lines: string[]; comments: string[]} {
    let code = '';
    const comments: string[] = [''];
    let quote = '';
    let depth = 0;
    let mode: '' | 'line' | 'block' = '';
    for (let i = 0; i < source.length; i++) {
        const ch = source[i];
        const next = source[i + 1];
        if (ch === '\n') {
            comments.push('');
            if (mode === 'line') {
                mode = '';
            }
            code += ch;
        } else if (mode === 'line') {
            comments[comments.length - 1] += ch;
        } else if (mode === 'block') {
            if (ch === '*' && next === '/') {
                mode = '';
                code += ' ';
                i++;
            }
            code += ' ';
        } else if (quote) {
            code += ch;
            if (ch === '\\') {
                code += next ?? '';
                i++;
            } else if (ch === quote) {
                quote = '';
            }
        } else if (ch === '/' && next === '*') {
            mode = 'block';
            code += '  ';
            i++;
        } else if (ch === '/' && next === '/' && depth === 0) {
            mode = 'line';
            i++;
        } else {
            if (ch === '"' || ch === '\'') {
                quote = ch;
            } else if (ch === '(') {
                depth++;
            } else if (ch === ')') {
                depth = Math.max(0, depth - 1);
            } else if (ch === ';' || ch === '{' || ch === '}') {
                depth = 0;
            }
            code += ch;
        }
    }
    return {lines: code.split('\n'), comments};
}

// Index of the first `;`, `{` or `}` outside a string, or -1.
function findEnd(text: string): number {
    let quote = '';
    for (let i = 0; i < text.length; i++) {
        const ch = text[i];
        if (quote) {
            if (ch === '\\') {
                i++;
            } else if (ch === quote) {
                quote = '';
            }
        } else if (ch === '"' || ch === '\'') {
            quote = ch;
        } else if (ch === ';' || ch === '{' || ch === '}') {
            return i;
        }
    }
    return -1;
}

// One spelling for values: single spaces, `, ` after commas, none inside parentheses.
function normalize(value: string): string {
    return value.replace(/\s+/g, ' ').replace(/\s*,\s*/g, ', ').replace(/\(\s+/g, '(').replace(/\s+\)/g, ')').trim();
}

function readDeclarations(source: string): Declaration[] {
    const {lines, comments} = splitComments(source);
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

    lines.forEach((code, i) => {
        const comment = comments[i];
        let rest = code;
        while (rest.trim()) {
            if (!pending) {
                const trimmed = rest.trim();
                if (!(/^[a-z-]+\s*:/).test(trimmed)) {
                    // A selector, an at-rule, a SCSS variable or a closing brace.
                    const end = findEnd(trimmed);
                    rest = end >= 0 ? trimmed.slice(end + 1) : '';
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
            const end = findEnd(rest);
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

// Every var() call in the value, nested ones included, with its fallback if any.
function varCalls(value: string): Array<{name: string; fallback?: string}> {
    const calls: Array<{name: string; fallback?: string}> = [];
    const re = /var\(/g;
    for (let m = re.exec(value); m; m = re.exec(value)) {
        let depth = 1;
        let j = re.lastIndex;
        for (; j < value.length && depth > 0; j++) {
            if (value[j] === '(') {
                depth++;
            } else if (value[j] === ')') {
                depth--;
            }
        }
        const [name, ...fallback] = splitTop(value.slice(re.lastIndex, j - 1), ',');
        calls.push({name: (name ?? '').trim(), fallback: fallback.length ? fallback.join(', ') : undefined});
    }
    return calls;
}

function tokenFallbackOk(d: Declaration) {
    return varCalls(d.value).every(({name, fallback}) => {
        if (name.startsWith('--okr-') && fallback === undefined) {
            return false;
        }
        const registered = TOKEN_VALUES[name];
        return registered === undefined || fallback === undefined || normalize(fallback) === registered;
    });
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
        if (p === 'box-shadow' && !['none', 'inherit'].includes(d.value) && !normalize(d.value).includes(HAIRLINE)) {
            report('shadow-hairline');
        }
        if ((/^(transition|animation)(-[a-z-]+)?$/).test(p) && !transitionOk(d)) {
            report('transition');
        }
    }
    return violations;
}
