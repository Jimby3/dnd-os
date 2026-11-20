import { describe, expect, it } from 'vitest';
import {
	addWaypoint,
	measureLabel,
	radiusLabel,
	ownerColor,
	pathFeet,
	drawingAt,
	movedDrawing,
	applyEvent,
	applySnapshot,
	clampZoom,
	clearMeasurement,
	clearPointer,
	emptyState,
	fitView,
	feetToSquares,
	fogLabel,
	lightPresets,
	matchPreset,
	squaresToFeet,
	visionPresets,
	moveToken,
	newId,
	receiveChatHistory,
	receiveChatMessage,
	receiveError,
	receiveHistory,
	receiveMeasurement,
	receivePing,
	receivePointer,
	pingRings,
	pointerAlpha,
	pushTrail,
	receiveRoll,
	receiveSecret,
	rejectPending,
	rowRuns,
	snapPoint,
	topFogAt,
	wallAt,
	type Drawing
} from './state';

describe('table state', () => {
	it('receives and clears temporary pointers, then clears them on snapshot and map change', () => {
		const s = emptyState();
		const pointer = {
			id: 'p1',
			account: 'a',
			name: 'A',
			role: 'player' as const,
			color: '#30a46c',
			x: 10,
			y: 20
		};
		receivePointer(s, pointer);
		receivePointer(s, { ...pointer, x: 15 });
		expect(s.pointers).toEqual([{ ...pointer, x: 15 }]);
		clearPointer(s, 'p1');
		expect(s.pointers).toEqual([]);
		receivePointer(s, pointer);
		applySnapshot(s, {});
		expect(s.pointers).toEqual([]);
		receivePointer(s, pointer);
		applyEvent(s, { type: 'map.set', rev: 1, payload: { url: 'map', width: 100, height: 100, grid: 10 } });
		expect(s.pointers).toEqual([]);
	});
	it('fades a pointer out by 2 s and keeps a 12-point trail', () => {
		expect(pointerAlpha(0)).toBe(1);
		expect(pointerAlpha(1500)).toBe(1);
		expect(pointerAlpha(1750)).toBe(0.5);
		expect(pointerAlpha(2000)).toBe(0);
		let trail: number[][] = [];
		for (let i = 0; i < 15; i++) trail = pushTrail(trail, [i, i]);
		expect(trail).toHaveLength(12);
		expect(trail[0]).toEqual([3, 3]);
		expect(trail[11]).toEqual([14, 14]);
	});
	it('receives pings with a new id each time and draws rings for 1.5 s', () => {
		const s = emptyState();
		const ping = { account: 'a', name: 'A', x: 1, y: 2, focus: false };
		receivePing(s, ping);
		const first = s.ping!.id;
		receivePing(s, { ...ping, focus: true });
		expect(s.ping).toEqual({ ...ping, focus: true, id: first + 1 });
		expect(pingRings(0, false)).toHaveLength(1);
		expect(pingRings(600, false)).toHaveLength(3);
		expect(pingRings(1400, false)).toHaveLength(1);
		expect(pingRings(1500, false)).toEqual([]);
		// Reduced motion: one static ring for the whole 1.5 s.
		expect(pingRings(0, true)).toEqual([{ r: 32, alpha: 1 }]);
		expect(pingRings(1400, true)).toEqual([{ r: 32, alpha: 1 }]);
	});
	it('map.set loads the walls of the map asset and keeps them out of the map', () => {
		const s = emptyState();
		s.walls = [{ id: 'old', x1: 0, y1: 0, x2: 1, y2: 1 }];
		const wall = { id: 'map-0', x1: 5, y1: 0, x2: 5, y2: 10 };
		applyEvent(s, {
			type: 'map.set',
			rev: 1,
			payload: { url: 'map', width: 10, height: 10, grid: 5, walls: [wall] }
		});
		expect(s.walls).toEqual([wall]);
		expect(s.map).not.toHaveProperty('walls');
	});
	it('creates unique UUIDs without secure-context-only browser APIs', () => {
		const first = newId();
		const second = newId();
		expect(first).toMatch(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/);
		expect(second).not.toBe(first);
	});

	it('loads snapshots and applies every room change in order', () => {
		const s = emptyState();
		applySnapshot(s, { rev: 0, tokens: {}, fog: [] });
		const changes = [
			['map.set', { url: '/map.svg', width: 100, height: 80, grid: 10 }],
			['token.add', { id: 't', name: 'A', x: 5, y: 5, hidden: true }],
			['token.move', { id: 't', x: 15, y: 15 }],
			['token.update', { id: 't', hidden: false }],
			[
				'fog.add',
				{
					id: 'f',
					mode: 'reveal',
					shape: 'poly',
					points: [
						[0, 0],
						[1, 1]
					]
				}
			],
			[
				'fog.add',
				{
					id: 'g',
					mode: 'hide',
					shape: 'rect',
					points: [
						[0, 0],
						[10, 10]
					]
				}
			]
		] as const;
		for (const [i, [type, payload]] of changes.entries())
			expect(applyEvent(s, { type, payload, rev: i + 1 })).toBe(true);
		expect(s.map?.url).toBe('/map.svg');
		expect(s.tokens.t.hidden).toBe(false);
		expect(s.fog.map((f) => f.id)).toEqual(['f', 'g']);
		expect(applyEvent(s, { type: 'fog.remove', payload: { id: 'f' }, rev: 7 })).toBe(true);
		expect(s.fog.map((f) => f.id)).toEqual(['g']);
		expect(applyEvent(s, { type: 'token.remove', payload: { id: 't' }, rev: 8 })).toBe(true);
		expect(applyEvent(s, { type: 'fog.clear', payload: {}, rev: 9 })).toBe(true);
		expect(s.tokens.t).toBeUndefined();
		expect(s.fog).toEqual([]);
		expect(
			applyEvent(s, {
				type: 'token.add',
				payload: { id: 'secret', name: 'Hidden', x: 2, y: 2, hidden: true },
				rev: 10
			})
		).toBe(true);
		expect(applyEvent(s, { type: 'token.remove', payload: { id: 'secret' }, rev: 11 })).toBe(true);
		expect(s.tokens.secret).toBeUndefined();
	});
	it('keeps the player permission map from snapshots and live updates', () => {
		const s = emptyState();
		applySnapshot(s, { perms: { 'token.move': false, 'dice.roll': true } });
		expect(s.perms).toEqual({ 'token.move': false, 'dice.roll': true });
		s.perms = { combat: false };
		expect(s.perms.combat).toBe(false);
	});
	it('loads chat snapshots and deduplicates live messages and older pages', () => {
		const s = emptyState();
		const first = {
			id: '1',
			sender_account_id: 'a',
			sender_name: 'A',
			text: 'hello',
			to: [],
			created_at: 'now'
		};
		const older = { ...first, id: '0', text: 'older' };
		applySnapshot(s, { messages: [first], moreMessages: true });
		receiveChatMessage(s, first);
		receiveChatHistory(s, [older, first], false);
		expect(s.messages.map((message) => message.id)).toEqual(['0', '1']);
		expect(s.moreMessages).toBe(false);
		receiveError(s, { for: 'chat.send', error: 'denied' });
		expect(s.chatError).toBe('denied');
	});
	it('defaults old map scale and applies transient measurement messages', () => {
		const s = emptyState();
		applySnapshot(s, { map: { url: '/map', width: 100, height: 100, grid: 10 } as any });
		expect(s.map?.feetPerGrid).toBe(5);
		receiveMeasurement(s, {
			id: 'm',
			owner: 'Aria',
			kind: 'range',
			points: [
				[10, 10],
				[10, 20]
			],
			feet: 5,
			radius: 10
		});
		expect(s.measurements).toHaveLength(1);
		clearMeasurement(s, 'm');
		expect(s.measurements).toEqual([]);
	});
	it('applies grid settings and accepted sizes, then recovers a missed revision', () => {
		const s = emptyState();
		applySnapshot(s, {
			rev: 1,
			map: { url: '/map', width: 100, height: 100, grid: 10 } as any,
			tokens: { t: { id: 't', name: 'Hero', x: 15, y: 15, hidden: false } }
		});
		expect(s.map).toMatchObject({ gridVisible: true, snap: true });
		expect(
			applyEvent(s, { type: 'map.settings', rev: 2, payload: { ...s.map, gridVisible: false, snap: false } })
		).toBe(true);
		expect(applyEvent(s, { type: 'token.update', rev: 3, payload: { id: 't', size: 2, x: 20, y: 20 } })).toBe(
			true
		);
		expect(s.tokens.t).toMatchObject({ size: 2, x: 20, y: 20 });
		expect(
			applyEvent(s, { type: 'asset.add', rev: 4, payload: { id: 'p', kind: 'prop', size: 2, x: 40, y: 40 } })
		).toBe(true);
		expect(applyEvent(s, { type: 'asset.update', rev: 5, payload: { id: 'p', size: 3, x: 45, y: 45 } })).toBe(
			true
		);
		expect(s.assets.p).toMatchObject({ size: 3, x: 45 });
		expect(applyEvent(s, { type: 'map.settings', rev: 7, payload: { grid: 20 } })).toBe(false);
		applySnapshot(s, {
			rev: 7,
			map: { url: '/map', width: 100, height: 100, grid: 20, feetPerGrid: 5, gridVisible: true, snap: true },
			tokens: { t: { id: 't', name: 'Hero', x: 25, y: 25, size: 2, hidden: false } },
			assets: { p: { id: 'p', asset_id: 'a', kind: 'prop', image: '/a', x: 40, y: 40, size: 3 } }
		});
		expect(s.needsSync).toBe(false);
		expect(s.map).toMatchObject({ grid: 20, gridVisible: true, snap: true });
		expect(s.tokens.t.size).toBe(2);
		expect(s.assets.p.size).toBe(3);
	});
	it('labels, hit-tests, and clamps table view values', () => {
		const shapes = [
			{
				id: 'a',
				mode: 'reveal' as const,
				shape: 'rect' as const,
				points: [
					[0, 0],
					[20, 20]
				]
			},
			{
				id: 'b',
				mode: 'hide' as const,
				shape: 'poly' as const,
				points: [
					[0, 0],
					[20, 0],
					[20, 20],
					[0, 20]
				]
			}
		];
		expect(fogLabel(shapes[0], 2)).toBe('Reveal rect 3');
		expect(topFogAt(shapes, 10, 10)).toBe('b');
		expect(topFogAt(shapes, 30, 30)).toBeNull();
		expect(clampZoom(10)).toBe(4);
		expect(clampZoom(0.1)).toBe(0.25);
		expect(fitView(1000, 500, { url: '', width: 100, height: 100, grid: 10, feetPerGrid: 5 })).toEqual({
			scale: 4.8,
			x: 260,
			y: 10
		});
	});
	it('flags revision gaps and restores rejected local moves', () => {
		const s = emptyState();
		applySnapshot(s, { rev: 2, tokens: { t: { id: 't', name: 'A', x: 1, y: 2, hidden: false } } });
		expect(applyEvent(s, { type: 'map.set', payload: {}, rev: 4 })).toBe(false);
		expect(s.needsSync).toBe(true);
		moveToken(s, 't', 20, 30);
		rejectPending(s);
		expect(s.tokens.t).toMatchObject({ x: 1, y: 2 });
	});
	it('applies account view updates and map resets', () => {
		const s = emptyState();
		expect(
			applyEvent(s, {
				type: 'view.set',
				rev: 1,
				payload: {
					tokens: { visible: { id: 'visible', name: 'Visible', x: 1, y: 2, hidden: false } },
					visibility: [{ x: 0, y: 0 }],
					exploration: [
						{ x: 0, y: 0 },
						{ x: 1, y: 0 }
					],
					assets: {
						chest: { id: 'chest', asset_id: 'a', kind: 'prop', image: '/c.png', x: 5, y: 5, size: 1 }
					}
				}
			})
		).toBe(true);
		expect(Object.keys(s.tokens)).toEqual(['visible']);
		expect(s.visibility).toEqual([{ x: 0, y: 0 }]);
		expect(s.exploration).toHaveLength(2);
		expect(Object.keys(s.assets)).toEqual(['chest']);
		expect(
			applyEvent(s, { type: 'map.set', rev: 2, payload: { url: 'next', width: 10, height: 10, grid: 5 } })
		).toBe(true);
		expect(s.walls).toEqual([]);
		expect(s.exploration).toEqual([]);
	});
	it('applies combat views and requests a snapshot on a combat revision gap', () => {
		const s = emptyState();
		applySnapshot(s, { rev: 1 });
		receiveError(s, { for: 'combat.add', error: 'permission denied' });
		expect(s.combatError).toBe('permission denied');
		expect(s.rollError).toBe('');
		const combat = {
			round: 1,
			active: 'hero',
			entries: [{ id: 'hero', name: 'Hero', init: 12, hidden: false, owner: 'p', conditions: [] }]
		};
		expect(applyEvent(s, { type: 'combat.set', payload: combat, rev: 2 })).toBe(true);
		expect(s.combat.active).toBe('hero');
		expect(s.combatError).toBe('');
		receiveError(s, { for: 'dice.roll', error: 'bad roll' });
		expect(s.rollError).toBe('bad roll');
		expect(applyEvent(s, { type: 'combat.set', payload: combat, rev: 4 })).toBe(false);
		expect(s.needsSync).toBe(true);
	});
	const saved = {
		id: 'saved',
		roller_account_id: 'a',
		roller_name: 'Aria',
		expression: '1d20',
		dice: [12],
		modifier: 0,
		total: 12,
		created_at: '2026-10-30T10:00:00Z'
	};
	it('restores saved rolls without animation and marks the latest live roll', () => {
		const s = emptyState();
		applySnapshot(s, { rolls: [saved], moreRolls: true });
		expect(s.rolls).toEqual([saved]);
		expect(s.moreRolls).toBe(true);
		expect(s.lastRoll).toBeNull();
		receiveRoll(s, { ...saved, id: 'live' });
		expect(s.rolls.map((r) => r.id)).toEqual(['saved', 'live']);
		expect(s.lastRoll?.id).toBe('live');
	});
	it('prepends older history pages without duplicates and tracks more', () => {
		const s = emptyState();
		applySnapshot(s, { rolls: [{ ...saved, id: 'c' }], moreRolls: true });
		receiveHistory(
			s,
			[
				{ ...saved, id: 'a' },
				{ ...saved, id: 'b' },
				{ ...saved, id: 'c' }
			],
			false
		);
		expect(s.rolls.map((r) => r.id)).toEqual(['a', 'b', 'c']);
		expect(s.moreRolls).toBe(false);
		expect(s.lastRoll).toBeNull();
	});
	it('records a secret roll notice and clears it on a new snapshot', () => {
		const s = emptyState();
		receiveSecret(s, 'Dee');
		const first = s.secret!.id;
		receiveSecret(s, 'Dee');
		expect(s.secret).toEqual({ id: first + 1, name: 'Dee' });
		applySnapshot(s, {});
		expect(s.secret).toBeNull();
	});
	it('syncs drawings from snapshots and events, and clears them on map.set', () => {
		const s = emptyState();
		applySnapshot(s, { rev: 0, drawings: undefined });
		expect(s.drawings).toEqual([]);
		applySnapshot(s, {
			rev: 0,
			drawings: [{ id: 'a', kind: 'text', color: '#f5f5f5', x: 1, y: 2, text: 'hi' }]
		});
		expect(s.drawings).toHaveLength(1);
		expect(
			applyEvent(s, {
				type: 'drawing.add',
				payload: {
					id: 'b',
					kind: 'stroke',
					color: '#e5484d',
					width: 4,
					points: [
						[0, 0],
						[1, 1]
					]
				},
				rev: 1
			})
		).toBe(true);
		expect(applyEvent(s, { type: 'drawing.remove', payload: { id: 'a' }, rev: 2 })).toBe(true);
		expect(s.drawings.map((d) => d.id)).toEqual(['b']);
		expect(
			applyEvent(s, { type: 'map.set', payload: { url: '/m.svg', width: 1, height: 1, grid: 0 }, rev: 3 })
		).toBe(true);
		expect(s.drawings).toEqual([]);
		expect(applyEvent(s, { type: 'drawing.add', payload: { id: 'c' }, rev: 9 })).toBe(false);
		expect(s.needsSync).toBe(true);
	});
});

describe('rowRuns', () => {
	it('merges touching cells in a row and covers the same cells', () => {
		const cells = [
			{ x: 3, y: 1 },
			{ x: 1, y: 1 },
			{ x: 2, y: 1 },
			{ x: 5, y: 1 },
			{ x: 2, y: 0 }
		];
		const runs = rowRuns(cells);
		expect(runs).toEqual([
			{ x: 2, y: 0, w: 1 },
			{ x: 1, y: 1, w: 3 },
			{ x: 5, y: 1, w: 1 }
		]);
		const covered = runs.flatMap((r) => Array.from({ length: r.w }, (_, i) => `${r.x + i}:${r.y}`));
		expect(covered.sort()).toEqual(cells.map((c) => `${c.x}:${c.y}`).sort());
	});
});

describe('snapPoint', () => {
	const map = { url: 'm', width: 700, height: 490, grid: 70, feetPerGrid: 5 };
	it('snaps to the nearest corner or edge midpoint', () => {
		expect(snapPoint(map, 72, 66)).toEqual([70, 70]);
		expect(snapPoint(map, 100, 72)).toEqual([105, 70]);
		expect(snapPoint(map, 68, 110)).toEqual([70, 105]);
		// A cell center is never a target.
		expect(snapPoint(map, 105, 105)).not.toEqual([105, 105]);
	});
	it('uses the grid offset', () => {
		const shifted = { ...map, gridOffsetX: 35, gridOffsetY: 35 };
		expect(snapPoint(shifted, 33, 40)).toEqual([35, 35]);
		expect(snapPoint(shifted, 70, 36)).toEqual([70, 35]);
	});
	it('stays on the map', () => {
		expect(snapPoint({ ...map, gridOffsetX: 35 }, 2, 3)).toEqual([0, 0]);
		expect(snapPoint(map, 699, 489)).toEqual([700, 490]);
	});
});

describe('wallAt', () => {
	const walls = [
		{ id: 'a', x1: 0, y1: 0, x2: 100, y2: 0 },
		{ id: 'b', x1: 50, y1: -50, x2: 50, y2: 50 }
	];
	it('finds the topmost wall near a point', () => {
		expect(wallAt(walls, 20, 3, 5)).toBe('a');
		expect(wallAt(walls, 50, 1, 5)).toBe('b');
		expect(wallAt(walls, 120, 0, 5)).toBeNull();
	});
});

describe('drawingAt', () => {
	const base = { color: '#f5f5f5', width: 2 };
	const stroke: Drawing = {
		...base,
		id: 's',
		kind: 'stroke',
		points: [
			[0, 0],
			[100, 0],
			[100, 100]
		]
	};
	const line: Drawing = {
		...base,
		id: 'l',
		kind: 'line',
		points: [
			[0, 200],
			[100, 300]
		]
	};
	const rect: Drawing = {
		...base,
		id: 'r',
		kind: 'rect',
		points: [
			[300, 300],
			[200, 200]
		]
	};
	const circle: Drawing = {
		...base,
		id: 'c',
		kind: 'circle',
		points: [
			[500, 500],
			[550, 500]
		]
	};
	const note: Drawing = { color: '#f5f5f5', id: 'n', kind: 'text', x: 600, y: 0, text: 'Door' };
	const all = [stroke, line, rect, circle, note];
	it('hits each kind near its line and misses elsewhere', () => {
		expect(drawingAt(all, 100, 50, 4)).toBe('s');
		expect(drawingAt(all, 50, 250, 4)).toBe('l');
		expect(drawingAt(all, 250, 202, 4)).toBe('r');
		expect(drawingAt(all, 250, 250, 4)).toBeNull();
		expect(drawingAt(all, 500, 452, 4)).toBe('c');
		expect(drawingAt(all, 500, 500, 4)).toBeNull();
		expect(drawingAt(all, 620, 10, 4)).toBe('n');
		expect(drawingAt(all, 620, 60, 4)).toBeNull();
	});
	it('skips drawings the user may not change and prefers the top one', () => {
		const top: Drawing = { ...line, id: 'top' };
		expect(drawingAt([line, top], 50, 250, 4)).toBe('top');
		expect(drawingAt([line, top], 50, 250, 4, (d) => d.id !== 'top')).toBe('l');
	});
	it('moves points and note positions', () => {
		expect(movedDrawing(rect, 5, -5).points).toEqual([
			[305, 295],
			[205, 195]
		]);
		expect(movedDrawing(note, 1, 2)).toMatchObject({ x: 601, y: 2 });
	});
});

describe('measurement labels and waypoints', () => {
	const map = { url: '', width: 700, height: 700, grid: 70, feetPerGrid: 5 };
	it('labels feet and squares', () => {
		expect(measureLabel(30, 5)).toBe('30 ft · 6 sq');
		expect(measureLabel(17.32, 5)).toBe('17.3 ft · 3.5 sq');
		expect(measureLabel(20, 10)).toBe('20 ft · 2 sq');
	});
	it('labels an effect radius in feet', () => {
		expect(radiusLabel(8, 5)).toBe('20 ft radius');
		expect(radiusLabel(3, 5)).toBe('7.5 ft radius');
	});
	it('sums path segments by the server rule', () => {
		expect(
			pathFeet(map, [
				[35, 35],
				[175, 35],
				[175, 175]
			])
		).toBe(20);
		expect(
			pathFeet(map, [
				[35, 35],
				[245, 245]
			])
		).toBe(20);
	});
	it('adds waypoints up to the limit and skips near points', () => {
		let points = [[0, 0]];
		expect(addWaypoint(points, [2, 0], 5)).toBe(points);
		for (let i = 1; i < 10; i++) points = addWaypoint(points, [i * 10, 0], 5);
		expect(points).toHaveLength(7);
	});
	it('gives one owner one stable color token', () => {
		expect(ownerColor('Ada')).toBe(ownerColor('Ada'));
		expect(ownerColor('Ada')).toMatch(/^--owner-[1-6]$/);
	});
});

describe('light and vision presets', () => {
	it('converts feet and squares at 5 ft and 10 ft per square', () => {
		expect(feetToSquares({ feetPerGrid: 5 }, 20)).toBe(4);
		expect(feetToSquares({ feetPerGrid: 10 }, 20)).toBe(2);
		expect(squaresToFeet({ feetPerGrid: 5 }, 5)).toBe(25);
		expect(squaresToFeet({ feetPerGrid: 10 }, 5)).toBe(50);
		expect(feetToSquares({ feetPerGrid: 0 }, 10)).toBe(2);
	});
	it('matches a size to a preset for the checked state', () => {
		expect(matchPreset({ feetPerGrid: 5 }, lightPresets, 4)?.label).toBe('Torch');
		expect(matchPreset({ feetPerGrid: 10 }, lightPresets, 2)?.label).toBe('Torch');
		expect(matchPreset({ feetPerGrid: 5 }, lightPresets, 5)).toBeUndefined();
		expect(matchPreset({ feetPerGrid: 5 }, visionPresets, 0)?.label).toBe('Normal');
		expect(matchPreset({ feetPerGrid: 5 }, visionPresets, 12)?.feet).toBe(60);
	});
});
