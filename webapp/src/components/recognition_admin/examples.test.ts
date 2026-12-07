import {VALUE_EXAMPLES, planExampleAdds, sameValueName} from './examples';
import {messages} from './test_utils';

describe('value examples', () => {
    test('offers five examples in a fixed order with messages in both languages', () => {
        expect(VALUE_EXAMPLES.map((e) => e.emoji)).toEqual(['handshake', 'rocket', 'jigsaw', 'fire', 'seedling']);
        const ko = messages('ko');
        const en = messages('en');
        expect(VALUE_EXAMPLES.map((e) => ko[e.name.id])).toEqual(['고객 중심', '주도성', '협업', '도전', '성장']);
        expect(VALUE_EXAMPLES.map((e) => en[e.name.id])).toEqual(['Customer focus', 'Ownership', 'Collaboration', 'Challenge', 'Growth']);
        for (const e of VALUE_EXAMPLES) {
            expect(ko[e.description.id]).toBeTruthy();
            expect(en[e.description.id]).toBeTruthy();
        }
        expect(ko[VALUE_EXAMPLES[1].description.id]).toBe('시키기 전에 먼저 움직이고 결과를 만든다');
    });

    test('compares names ignoring case and outer spaces', () => {
        expect(sameValueName(' Ownership ', 'ownership')).toBe(true);
        expect(sameValueName('Owner ship', 'ownership')).toBe(false);
    });

    test('plans to add the examples in order, skipping names the team has', () => {
        const examples = [{name: '고객 중심'}, {name: 'Ownership'}, {name: '협업'}];
        const plan = planExampleAdds(examples, [' ownership ', '다른 가치']);
        expect(plan.add).toEqual([{name: '고객 중심'}, {name: '협업'}]);
        expect(plan.skipped).toEqual([{name: 'Ownership'}]);

        expect(planExampleAdds(examples, []).skipped).toEqual([]);
    });
});
