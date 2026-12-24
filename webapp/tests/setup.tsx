// Copyright (c) 2015-present Mattermost, Inc. All Rights Reserved.
// See LICENSE.txt for license information.

// Jest setup. Component test helpers are added in roadmap 0-4.
export {};

// Each test file ends with the accessibility sweep over the screen states it drew
// (src/a11y/sweep.ts).
afterAll(async () => {
    const {sweep} = await import('a11y/sweep');
    const found = await sweep();
    if (found.length > 0) {
        throw new Error(`accessibility sweep: ${found.length} finding(s)\n${found.map((f) => `${f.rule}: ${f.help}\n    ${f.html}`).join('\n')}`);
    }
}, 120000);
