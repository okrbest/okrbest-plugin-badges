import fs from 'fs';
import path from 'path';

// Small things a reader of the markup needs, read from the source where the screens' own
// tests do not draw them (specs/034-a11y-followup FR-007, FR-009).
const read = (file: string) => fs.readFileSync(path.join(__dirname, '..', 'components', file), 'utf8');

test('a button that repeats on every row names its row', () => {
    // Mutual recognition pairs: "mark as reviewed" for which pair.
    expect(read('recognition_admin/mutual_review_section.tsx')).toMatch(/aria-label=\{rowAction\(intl, [^)]*'rr\.reviews\.review'/);

    // Rewards in the panel: "redeem" which reward.
    expect(read('recognition_panel/rewards_tab.tsx')).toMatch(/aria-label=\{rowAction\(intl, [^)]*'rr\.redeem\.request'/);

    // A card's Edit and Cancel point at the card's headline.
    const card = read('recognition_card/card_view.tsx');
    expect(card.match(/aria-describedby=\{headlineID\}/g)).toHaveLength(2);
    expect(card).toMatch(/<span id=\{headlineID\}>\{headline\}<\/span>/);
});

test('the celebrations table names each row by its person', () => {
    expect(read('recognition_admin/celebrations_tab.tsx')).toMatch(/<th scope='row'>\{person\(m\.user_id\)\}<\/th>/);
});

test('the weekly chart gives its numbers as a table anyone can open when the bars carry no labels', () => {
    const chart = read('recognition_admin/analytics_parts.tsx');
    expect(chart).toMatch(/<details className='AnalyticsWeeks__values'>/);
});

test('"try again" is a button next to the alert, not inside it', () => {
    const tab = read('feedback/feedback_tab.tsx');
    const failed = tab.slice(tab.indexOf("load.status === 'failed'"), tab.indexOf("'rr.feedback.tab.retry'"));
    expect(failed).toMatch(/<p role='alert'>/);
    expect(failed).not.toMatch(/<div\s+className='FeedbackTab__state'\s+role='alert'/);
});

test('long descriptions are cut with a way to read them whole', () => {
    expect(read('recognition_admin/values_tab.tsx').match(/<Clamped\b/g)).toHaveLength(3);
    expect(read('recognition_panel/rewards_tab.tsx')).toMatch(/<Clamped\b/);
});
