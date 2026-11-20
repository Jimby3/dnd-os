export function moveUp<T>(items: T[], index: number): T[] {
	return moveToIndex(items, index, index - 1);
}

export function moveDown<T>(items: T[], index: number): T[] {
	return moveToIndex(items, index, index + 1);
}

export function dropIndex(from: number, over: number, after: boolean, length: number): number {
	const target = over + (after ? 1 : 0);
	return Math.max(0, Math.min(length - 1, target > from ? target - 1 : target));
}

export function moveToIndex<T>(items: T[], from: number, to: number): T[] {
	if (from < 0 || from >= items.length || to < 0 || to >= items.length || from === to) return items;
	const next = [...items];
	const [item] = next.splice(from, 1);
	next.splice(to, 0, item);
	return next;
}
