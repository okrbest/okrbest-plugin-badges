import {defineMessages} from 'react-intl';

// Example company values offered to a team that has none (design 5.3). They are saved
// in the language the admin sees them in.
const m = defineMessages({
    customerName: {id: 'rr.values.example.customer.name', defaultMessage: 'Customer focus'},
    customerDescription: {id: 'rr.values.example.customer.description', defaultMessage: "Start from the customer's problem and own it to the end"},
    ownershipName: {id: 'rr.values.example.ownership.name', defaultMessage: 'Ownership'},
    ownershipDescription: {id: 'rr.values.example.ownership.description', defaultMessage: 'Move before being asked and deliver results'},
    collaborationName: {id: 'rr.values.example.collaboration.name', defaultMessage: 'Collaboration'},
    collaborationDescription: {id: 'rr.values.example.collaboration.description', defaultMessage: 'Share what you know and help teammates succeed'},
    challengeName: {id: 'rr.values.example.challenge.name', defaultMessage: 'Challenge'},
    challengeDescription: {id: 'rr.values.example.challenge.description', defaultMessage: 'Set hard goals and learn from failure'},
    growthName: {id: 'rr.values.example.growth.name', defaultMessage: 'Growth'},
    growthDescription: {id: 'rr.values.example.growth.description', defaultMessage: 'Find a better way than yesterday and share what you learn'},
});

export type ValueExample = {
    key: string;
    emoji: string;
    name: {id: string; defaultMessage: string};
    description: {id: string; defaultMessage: string};
};

export const VALUE_EXAMPLES: ValueExample[] = [
    {key: 'customer', emoji: 'handshake', name: m.customerName, description: m.customerDescription},
    {key: 'ownership', emoji: 'rocket', name: m.ownershipName, description: m.ownershipDescription},
    {key: 'collaboration', emoji: 'jigsaw', name: m.collaborationName, description: m.collaborationDescription},
    {key: 'challenge', emoji: 'fire', name: m.challengeName, description: m.challengeDescription},
    {key: 'growth', emoji: 'seedling', name: m.growthName, description: m.growthDescription},
] as ValueExample[];

// sameValueName compares names the way the server does: ignoring case and outer spaces.
export function sameValueName(a: string, b: string): boolean {
    return a.trim().toLowerCase() === b.trim().toLowerCase();
}

// planExampleAdds splits the examples into those to add, in order, and those whose name
// the team already uses.
export function planExampleAdds<T extends {name: string}>(examples: T[], existingNames: string[]): {add: T[]; skipped: T[]} {
    const add: T[] = [];
    const skipped: T[] = [];
    for (const e of examples) {
        if (existingNames.some((n) => sameValueName(n, e.name))) {
            skipped.push(e);
        } else {
            add.push(e);
        }
    }
    return {add, skipped};
}
