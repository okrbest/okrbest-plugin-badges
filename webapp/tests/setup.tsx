// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// Jest setup. Component test helpers are added in roadmap 0-4.
export {};

// axe asks the canvas for a drawing surface, which the test page does not have; say so quietly.
HTMLCanvasElement.prototype.getContext = (() => null) as typeof HTMLCanvasElement.prototype.getContext;

// What is on the page goes to the accessibility sweep each time a test is about to act on it
// (a click, a key, a typed value), so the states in between are checked too, not only the
// last one (src/a11y/sweep.ts).
{
    const keep = () => {
        // The sweep module is loaded on first use, after the test file's own mocks.
        // eslint-disable-next-line @typescript-eslint/no-var-requires, global-require
        (require('a11y/sweep') as typeof import('a11y/sweep')).recordState(document.body);
    };
    const dispatch = EventTarget.prototype.dispatchEvent;
    EventTarget.prototype.dispatchEvent = function dispatchEvent(this: EventTarget, event: Event) {
        if (event.isTrusted === false && this instanceof Node && document.body.contains(this)) {
            keep();
        }
        return dispatch.call(this, event);
    };
    const click = HTMLElement.prototype.click;
    HTMLElement.prototype.click = function clickAndKeep(this: HTMLElement) {
        if (document.body.contains(this)) {
            keep();
        }
        return click.call(this);
    };
}

// Each test file ends with the accessibility sweep over the screen states it drew
// (src/a11y/sweep.ts).
afterAll(async () => {
    const {sweep} = await import('a11y/sweep');
    const found = await sweep();
    if (found.length > 0) {
        throw new Error(`accessibility sweep: ${found.length} finding(s)\n${found.map((f) => `${f.rule}: ${f.help}\n    ${f.html}`).join('\n')}`);
    }
}, 120000);
