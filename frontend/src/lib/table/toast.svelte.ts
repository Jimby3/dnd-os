// Short table messages at top centre. Errors stay longer than confirmations.
export type Toast = { id: number; text: string; tone: 'info' | 'error' };

export const toasts: Toast[] = $state([]);
let next = 0;

export function dismiss(id: number) {
	const i = toasts.findIndex((t) => t.id === id);
	if (i >= 0) toasts.splice(i, 1);
}

export function toast(text: string, tone: Toast['tone'] = 'info') {
	// The same text again restarts its timer instead of stacking.
	const same = toasts.find((t) => t.text === text);
	if (same) dismiss(same.id);
	const id = ++next;
	toasts.push({ id, text, tone });
	if (toasts.length > 3) toasts.shift();
	setTimeout(() => dismiss(id), tone === 'error' ? 8000 : 3500);
}
