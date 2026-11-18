import { beforeEach, describe, expect, it, vi } from 'vitest';
import type { Mock } from 'vitest';

vi.mock('./socket', () => ({ connectTable: vi.fn(() => ({ send: vi.fn(), close: vi.fn() })) }));
vi.mock('./toast.svelte', () => ({ toast: vi.fn() }));
import { connectTable } from './socket';
import { toast } from './toast.svelte';
import { Room } from './room.svelte';

type Events = { onEvent: (type: string) => void; onError: (e: { for?: string; error?: string }) => void };

function open() {
	const room = new Room('c');
	room.connect();
	return { room, events: (connectTable as Mock).mock.calls.at(-1)![3] as Events };
}

describe('sendConfirmed', () => {
	beforeEach(() => vi.clearAllMocks());

	it('toasts the message only after the server accepts', () => {
		const { room, events } = open();
		room.sendConfirmed('map.settings', {}, 'Grid aligned');
		expect(toast).not.toHaveBeenCalled();
		events.onEvent('map.settings');
		expect(toast).toHaveBeenCalledExactlyOnceWith('Grid aligned');
	});

	it('shows only the error toast after a rejection', () => {
		const { room, events } = open();
		room.sendConfirmed('map.settings', {}, 'Grid aligned');
		events.onError({ for: 'map.settings', error: 'grid size does not fit tokens' });
		events.onEvent('map.settings');
		expect(toast).toHaveBeenCalledExactlyOnceWith('grid size does not fit tokens', 'error');
	});
});

describe('revoked sockets', () => {
	beforeEach(() => vi.clearAllMocks());

	it('marks the room removed', () => {
		const room = new Room('c');
		room.connect();
		((connectTable as Mock).mock.calls.at(-1)![3] as { onRevoked: (r: string) => void }).onRevoked('removed');
		expect(room.removed).toBe(true);
	});

	it('calls onRoleChange after a role change', () => {
		const room = new Room('c');
		room.onRoleChange = vi.fn();
		room.connect();
		((connectTable as Mock).mock.calls.at(-1)![3] as { onRevoked: (r: string) => void }).onRevoked('role');
		expect(room.removed).toBe(false);
		expect(room.onRoleChange).toHaveBeenCalledOnce();
	});
});
