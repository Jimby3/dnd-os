// Short table messages at top centre. Errors stay longer than confirmations.
export type ToastAction = { label: string; run: () => void };
export type Toast = { id: number; text: string; tone: 'info' | 'error'; action?: ToastAction };

export const toasts: Toast[] = $state([]);
let next = 0;
/** How long a toast with an action stays. A deferred change waits as long. */
export const undoTime = 5000;

export function dismiss(id: number) {
	const i = toasts.findIndex((t) => t.id === id);
	if (i >= 0) toasts.splice(i, 1);
}

export function toast(text: string, tone: Toast['tone'] = 'info', action?: ToastAction) {
	// The same text again restarts its timer instead of stacking.
	const same = toasts.find((t) => t.text === text);
	if (same) dismiss(same.id);
	const id = ++next;
	toasts.push({ id, text, tone, action });
	if (toasts.length > 3) toasts.shift();
	setTimeout(() => dismiss(id), tone === 'error' ? 8000 : action ? undoTime : 3500);
}
