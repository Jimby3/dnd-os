import { describe, expect, it } from 'vitest';
import { History } from './history.svelte';
import { applyEvent, emptyState, type Drawing, type Fog } from './state';

function setup() {
	const state = emptyState();
	const sent: [string, unknown][] = [];
	// Fake server: applies the message to the state.
	const send = (type: string, p: unknown) => {
		sent.push([type, p]);
		const o = p as { id: string };
		const [c, op] = type.split('.');
		const arr = (c === 'fog' ? state.fog : c === 'wall' ? state.walls : state.drawings) as { id: string }[];
		if (op === 'add') arr.push(o);
		else
			arr.splice(
				arr.findIndex((x) => x.id === o.id),
				1
			);
	};
	return { state, sent, h: new History(send, () => state) };
}

describe('History', () => {
	it('undoes and redoes an add', () => {
		const { state, h } = setup();
		h.send('fog.add', { id: 'a', mode: 'reveal' });
		expect(h.canUndo).toBe(true);
		h.undo();
		expect(state.fog).toHaveLength(0);
		expect(h.canRedo).toBe(true);
		h.redo();
		expect(state.fog[0]).toMatchObject({ id: 'a', mode: 'reveal' });
	});
	it('restores a removed wall with its full object', () => {
		const { state, h } = setup();
		state.walls.push({ id: 'w', x1: 1, y1: 2, x2: 3, y2: 4 });
		h.send('wall.remove', { id: 'w' });
		h.undo();
		expect(state.walls[0]).toEqual({ id: 'w', x1: 1, y1: 2, x2: 3, y2: 4 });
	});
	it('a new action clears redo', () => {
		const { h } = setup();
		h.send('drawing.add', { id: 'd1' });
		h.undo();
		h.send('drawing.add', { id: 'd2' });
		expect(h.canRedo).toBe(false);
	});
	it('skips a target another user already removed', () => {
		const { state, sent, h } = setup();
		h.send('fog.add', { id: 'a' });
		h.send('fog.add', { id: 'b' });
		state.fog.splice(1, 1);
		h.undo();
		expect(state.fog).toHaveLength(0);
		expect(sent.at(-1)).toEqual(['fog.remove', { id: 'a' }]);
	});
	it('undoes the newest action before its echo arrives', () => {
		const state = emptyState();
		const sent: [string, unknown][] = [];
		// This server holds its echoes. The test applies them by hand.
		const h = new History(
			(type, p) => sent.push([type, p]),
			() => state
		);
		const fog: Fog = { id: 'a', mode: 'reveal', shape: 'rect', points: [] };
		h.send('fog.add', fog);
		state.fog.push(fog);
		h.sync();
		h.send('wall.add', { id: 'w', x1: 0, y1: 0, x2: 1, y2: 1 });
		h.undo();
		expect(sent.at(-1)).toEqual(['wall.remove', { id: 'w' }]);
	});
	it('drops an entry another user reverted after its echo', () => {
		const { state, h } = setup();
		h.send('fog.add', { id: 'a', mode: 'reveal' });
		h.send('wall.add', { id: 'w', x1: 0, y1: 0, x2: 1, y2: 1 });
		state.walls.splice(0, 1);
		h.sync();
		h.undo();
		expect(state.fog).toHaveLength(0);
	});
	it('ignores untracked messages', () => {
		const { h } = setup();
		h.send('token.move', { id: 't' });
		expect(h.canUndo).toBe(false);
	});
	it('undoes a DM token delete by adding the tokens back', () => {
		const state = emptyState();
		const sent: [string, unknown][] = [];
		state.tokens = {
			a: { id: 'a', name: 'A', x: 1, y: 2, hidden: false, conditions: ['prone'] },
			b: { id: 'b', name: 'B', x: 3, y: 4, hidden: false }
		};
		const send = (type: string, p: unknown) => {
			sent.push([type, p]);
			if (type === 'tokens.remove') for (const id of (p as { ids: string[] }).ids) delete state.tokens[id];
			if (type === 'token.add') state.tokens[(p as { id: string }).id] = p as never;
		};
		const h = new History(send, () => state, true);
		h.send('tokens.remove', { ids: ['a', 'b'] });
		expect(state.tokens).toEqual({});
		h.undo();
		expect(state.tokens.a).toMatchObject({ x: 1, y: 2, conditions: ['prone'] });
		expect(state.tokens.b).toBeDefined();
		h.redo();
		expect(sent.at(-1)).toEqual(['tokens.remove', { ids: ['a', 'b'] }]);
	});
	it('does not record token deletes for players', () => {
		const h = new History(
			() => {},
			() => emptyState()
		);
		h.send('tokens.remove', { ids: ['a'] });
		expect(h.canUndo).toBe(false);
	});
	it('undoes a drawing move and a clear of own drawings', () => {
		const state = emptyState();
		const sent: [string, unknown][] = [];
		const draw = (id: string, owner: string): Drawing => ({
			id,
			kind: 'line',
			color: '#f5f5f5',
			width: 2,
			points: [
				[0, 0],
				[1, 1]
			],
			owner
		});
		state.drawings = [draw('a', 'me'), draw('b', 'other')];
		const send = (type: string, p: unknown) => {
			sent.push([type, p]);
			applyEvent(state, { type, rev: state.rev + 1, payload: { owner: 'me', ...(p as object) } });
		};
		const h = new History(send, () => state, false, 'me');
		h.send('drawing.move', { id: 'a', dx: 5, dy: 0 });
		h.undo();
		expect(sent.at(-1)).toEqual(['drawing.move', { id: 'a', dx: -5, dy: -0 }]);
		expect(state.drawings[0].points).toEqual([
			[0, 0],
			[1, 1]
		]);
		h.send('drawing.clear', { mine: true });
		expect(state.drawings.map((d) => d.id)).toEqual(['b']);
		h.undo();
		expect(state.drawings.map((d) => d.id).sort()).toEqual(['a', 'b']);
		h.redo();
		expect(state.drawings.map((d) => d.id)).toEqual(['b']);
	});
});
