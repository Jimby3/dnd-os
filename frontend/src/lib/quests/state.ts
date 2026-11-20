export function progressText(done: number, total: number): string {
	return `${done} of ${total}`;
}

export function snapshot<T>(value: T): () => T {
	const previous = structuredClone(value);
	return () => structuredClone(previous);
}
