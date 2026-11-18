import { describe, expect, it } from 'vitest';
import { closeAction, tableSocketURL } from './socket';

const at = (url: string) => tableSocketURL(new URL(url));

describe('tableSocketURL', () => {
	it('uses same-origin /ws on https', () => {
		expect(at('https://dnd.jimmyohara.com/campaigns/1/table')).toBe('wss://dnd.jimmyohara.com/ws');
	});
	it('uses the backend port on plain http', () => {
		expect(at('http://100.112.103.70:3110/x')).toBe('ws://100.112.103.70:3111/ws');
		expect(at('http://127.0.0.1:3110/x')).toBe('ws://127.0.0.1:3111/ws');
	});
	it('uses a configured backend port', () => {
		expect(tableSocketURL(new URL('http://127.0.0.1:3270'), '', '3271')).toBe('ws://127.0.0.1:3271/ws');
	});
	it('prefers the override', () => {
		expect(tableSocketURL(new URL('http://a:3110'), 'wss://b/ws')).toBe('wss://b/ws');
	});
});

describe('closeAction', () => {
	it('backs off after a normal drop', () => {
		expect(closeAction({ code: 1006, reason: '' })).toEqual({});
	});
	it('stops after removal', () => {
		expect(closeAction({ code: 4001, reason: 'removed' })).toEqual({ reason: 'removed', retryIn: null });
	});
	it('reconnects at once after a role change', () => {
		expect(closeAction({ code: 4001, reason: 'role' })).toEqual({ reason: 'role', retryIn: 0 });
	});
});
