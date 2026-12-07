export type MoveDirection = 'up' | 'down';

// moveValue returns the order with the value moved one place, or null when it cannot move.
export function moveValue(ids: string[], id: string, direction: MoveDirection): string[] | null {
    const from = ids.indexOf(id);
    const to = direction === 'up' ? from - 1 : from + 1;
    if (from < 0 || to < 0 || to >= ids.length) {
        return null;
    }
    const next = [...ids];
    next[from] = ids[to];
    next[to] = id;
    return next;
}
