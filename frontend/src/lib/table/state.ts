import type { Body } from '../dice/throw';
export type MapData = {
	url: string;
	width: number;
	height: number;
	grid: number;
	gridOffsetX?: number;
	gridOffsetY?: number;
	feetPerGrid: number;
	gridVisible?: boolean;
	snap?: boolean;
	asset_id?: string;
};
export type Aura = { radius: number; color: string };
export type Token = {
	id: string;
	name: string;
	x: number;
	y: number;
	size?: number;
	hidden: boolean;
	image?: string;
	ownerAccountId?: string;
	currentHp?: number;
	maxHp?: number;
	lightRadius?: number;
	visionRadius?: number;
	auras?: Aura[];
	locked?: boolean;
	conditions?: string[];
};
export type Wall = { id: string; x1: number; y1: number; x2: number; y2: number };
export type Cell = { x: number; y: number };
export type AssetPlacement = {
	id: string;
	asset_id: string;
	kind: 'effect' | 'prop';
	image: string;
	x: number;
	y: number;
	size: number;
};
export type Measurement = {
	id: string;
	owner: string;
	kind: 'line' | 'range';
	points: [number, number][];
	feet: number;
	radius?: number;
};
export type Pointer = {
	id: string;
	account: string;
	name: string;
	role: 'dm' | 'player';
	color: string;
	x: number;
	y: number;
};
export type Ping = { id: number; account: string; name: string; x: number; y: number; focus: boolean };
export type Fog = { id: string; mode: 'reveal' | 'hide'; shape: 'rect' | 'poly'; points: number[][] };
export type Drawing = {
	id: string;
	kind: 'stroke' | 'line' | 'rect' | 'circle' | 'text';
	color: string;
	width?: number;
	points?: number[][];
	x?: number;
	y?: number;
	text?: string;
	owner?: string;
};
export type PenTool = 'off' | 'brush' | 'line' | 'rect' | 'circle' | 'eraser' | 'text';
export type Pen = { tool: PenTool; color: string; width: number };
/** Note text size in map pixels. */
export const noteSize = 24;
export const drawColors = ['#f5f5f5', '#e5484d', '#f5a524', '#30a46c', '#3e63dd', '#8e4ec6'];
export const drawWidths = [2, 4, 8];
export type Condition = { label: string; rounds: number };
export type CombatEntry = {
	id: string;
	name: string;
	init: number;
	mod?: number;
	tokenId?: string;
	hidden: boolean;
	owner: string;
	conditions: Condition[];
};
export type Combat = { round: number; active: string; masked?: boolean; entries: CombatEntry[] };
export type DiceRoll = {
	id: string;
	roller_account_id: string;
	roller_name: string;
	expression: string;
	dice: number[];
	modifier: number;
	total: number;
	mode?: '' | 'adv' | 'dis';
	kept_index?: number;
	hidden?: boolean;
	throws?: { steps: number; seed?: number; bodies: Body[] };
	created_at: string;
	/** Set when the roll came from a saved character sheet field. */
	sheet_details?: SheetDetails;
};
export type SheetModifier = { label: string; value: number };
export type SheetDetails = {
	sheet_id: string;
	character_name: string;
	selector: string;
	label: string;
	modifiers: SheetModifier[];
	health?: {
		kind: 'hit_dice' | 'death_save';
		contributions?: number[];
		healing_rolled?: number;
		hp_before: number;
		hp_after: number;
		hp_gained: number;
		hit_dice?: string;
		death_save_successes: number;
		death_save_failures: number;
		outcome?: 'success' | 'failure' | 'revived' | 'stable' | 'dead';
	};
};
export type ChatMessage = {
	id: string;
	sender_account_id: string;
	sender_name: string;
	text: string;
	to: string[];
	created_at: string;
};
export type State = {
	rev: number;
	map: MapData | null;
	tokens: Record<string, Token>;
	assets: Record<string, AssetPlacement>;
	fog: Fog[];
	drawings: Drawing[];
	walls: Wall[];
	visibility: Cell[];
	exploration: Cell[];
	combat: Combat;
	rolls: DiceRoll[];
	moreRolls: boolean;
	messages: ChatMessage[];
	moreMessages: boolean;
	chatError: string;
	lastRoll: DiceRoll | null;
	secret: { id: number; name: string } | null;
	rollError: string;
	combatError: string;
	needsSync: boolean;
	pending: Record<string, Token>;
	perms: Record<string, boolean>;
	measurements: Measurement[];
	pointers: Pointer[];
	/** The last ping. Its id changes on each ping. */
	ping: Ping | null;
};
// eslint-disable-next-line @typescript-eslint/no-explicit-any -- server JSON. applyEvent reads fields per event type.
export type Event = { type: string; rev: number; payload: any };
export function fogLabel(fog: Fog, index: number) {
	return `${fog.mode === 'reveal' ? 'Reveal' : 'Hide'} ${fog.shape === 'rect' ? 'rect' : 'polygon'} ${index + 1}`;
}
export function topFogAt(shapes: Fog[], x: number, y: number) {
	for (let i = shapes.length - 1; i >= 0; i--) {
		const shape = shapes[i];
		if (shape.shape === 'rect' && shape.points.length > 1) {
			const [[x1, y1], [x2, y2]] = shape.points;
			if (x >= Math.min(x1, x2) && x <= Math.max(x1, x2) && y >= Math.min(y1, y2) && y <= Math.max(y1, y2))
				return shape.id;
		} else {
			let inside = false;
			for (let a = 0, b = shape.points.length - 1; a < shape.points.length; b = a++) {
				const [ax, ay] = shape.points[a],
					[bx, by] = shape.points[b];
				if (ay > y !== by > y && x < ((bx - ax) * (y - ay)) / (by - ay) + ax) inside = !inside;
			}
			if (inside) return shape.id;
		}
	}
	return null;
}
export const clampZoom = (zoom: number) => Math.max(0.25, Math.min(4, zoom));
export function fitView(screenWidth: number, screenHeight: number, map: MapData) {
	const scale = Math.min(screenWidth / map.width, screenHeight / map.height) * 0.96;
	return { scale, x: (screenWidth - map.width * scale) / 2, y: (screenHeight - map.height * scale) / 2 };
}
export const emptyState = (): State => ({
	rev: 0,
	map: null,
	tokens: {},
	assets: {},
	fog: [],
	drawings: [],
	walls: [],
	visibility: [],
	exploration: [],
	combat: { round: 0, active: '', entries: [] },
	rolls: [],
	moreRolls: false,
	messages: [],
	moreMessages: false,
	chatError: '',
	lastRoll: null,
	secret: null,
	rollError: '',
	combatError: '',
	needsSync: false,
	pending: {},
	perms: {},
	measurements: [],
	pointers: [],
	ping: null
});
const mapDefaults = (map: MapData | null | undefined): MapData | null =>
	map
		? {
				...map,
				feetPerGrid: map.feetPerGrid ?? 5,
				gridOffsetX: map.gridOffsetX ?? 0,
				gridOffsetY: map.gridOffsetY ?? 0,
				gridVisible: map.gridVisible ?? true,
				snap: map.snap ?? true
			}
		: null;
export function newId() {
	const bytes = crypto.getRandomValues(new Uint8Array(16));
	bytes[6] = (bytes[6] & 0x0f) | 0x40;
	bytes[8] = (bytes[8] & 0x3f) | 0x80;
	const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
	return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}
export function applySnapshot(state: State, snapshot: Partial<State>) {
	state.rev = snapshot.rev ?? 0;
	state.map = mapDefaults(snapshot.map);
	state.tokens = snapshot.tokens ?? {};
	state.assets = snapshot.assets ?? {};
	state.fog = snapshot.fog ?? [];
	state.drawings = snapshot.drawings ?? [];
	state.walls = snapshot.walls ?? [];
	state.visibility = snapshot.visibility ?? [];
	state.exploration = snapshot.exploration ?? [];
	state.combat = snapshot.combat ?? { round: 0, active: '', entries: [] };
	state.rolls = snapshot.rolls ?? [];
	state.moreRolls = snapshot.moreRolls ?? false;
	state.messages = snapshot.messages ?? [];
	state.moreMessages = snapshot.moreMessages ?? false;
	state.chatError = '';
	state.lastRoll = null;
	state.secret = null;
	state.rollError = '';
	state.pending = {};
	state.needsSync = false;
	state.perms = snapshot.perms ?? {};
	state.measurements = [];
	state.pointers = [];
}
export const MAX_ROLLS = 1000;
export function receiveRoll(state: State, roll: DiceRoll) {
	state.rolls = [...state.rolls, roll].slice(-MAX_ROLLS);
	state.lastRoll = roll;
	state.rollError = '';
}
export function receiveError(state: State, error: { for?: string; error?: string }) {
	if (error.for?.startsWith('combat.')) state.combatError = error.error ?? 'The combat action failed.';
	else if (error.for?.startsWith('dice.')) state.rollError = error.error ?? 'The roll failed.';
	else if (error.for?.startsWith('chat.')) state.chatError = error.error ?? 'The chat action failed.';
}
let secretCount = 0;
export function receiveSecret(state: State, name: string) {
	state.secret = { id: ++secretCount, name };
}
/** Add an older page of rolls (oldest first) in front of the loaded rolls. */
export function receiveHistory(state: State, older: DiceRoll[], more: boolean) {
	const have = new Set(state.rolls.map((r) => r.id));
	state.rolls = [...older.filter((r) => !have.has(r.id)), ...state.rolls].slice(-MAX_ROLLS);
	state.moreRolls = more;
}
export function receiveChatMessage(state: State, message: ChatMessage) {
	if (!state.messages.some((item) => item.id === message.id)) state.messages = [...state.messages, message];
	state.chatError = '';
}
export function receiveChatHistory(state: State, older: ChatMessage[], more: boolean) {
	const have = new Set(state.messages.map((message) => message.id));
	state.messages = [...older.filter((message) => !have.has(message.id)), ...state.messages];
	state.moreMessages = more;
	state.chatError = '';
}
export function applyEvent(state: State, event: Event): boolean {
	if (event.rev !== state.rev + 1) {
		state.needsSync = true;
		return false;
	}
	const p = event.payload;
	switch (event.type) {
		case 'token.add':
			state.tokens[p.id] = p;
			break;
		case 'token.move':
			if (state.tokens[p.id]) Object.assign(state.tokens[p.id], { x: p.x, y: p.y });
			delete state.pending[p.id];
			break;
		case 'token.update':
			if (state.tokens[p.id]) Object.assign(state.tokens[p.id], p);
			break;
		case 'token.remove':
			delete state.tokens[p.id];
			delete state.pending[p.id];
			break;
		case 'tokens.move':
			for (const m of p.moves) {
				if (state.tokens[m.id]) Object.assign(state.tokens[m.id], { x: m.x, y: m.y });
				delete state.pending[m.id];
			}
			break;
		case 'tokens.update':
			for (const u of p.updates) if (state.tokens[u.id]) Object.assign(state.tokens[u.id], u);
			break;
		case 'tokens.remove':
			for (const id of p.ids) {
				delete state.tokens[id];
				delete state.pending[id];
			}
			break;
		case 'tokens.duplicate':
			for (const t of p.tokens) state.tokens[t.id] = t;
			break;
		case 'asset.add':
			state.assets[p.id] = p;
			break;
		case 'asset.update':
			if (state.assets[p.id]) Object.assign(state.assets[p.id], p);
			break;
		case 'asset.remove':
			delete state.assets[p.id];
			break;
		case 'fog.add':
			state.fog.push(p);
			break;
		case 'fog.remove':
			state.fog = state.fog.filter((shape) => shape.id !== p.id);
			break;
		case 'fog.clear':
			state.fog = [];
			break;
		case 'wall.add':
			state.walls.push(p);
			break;
		case 'wall.remove':
			state.walls = state.walls.filter((wall) => wall.id !== p.id);
			break;
		case 'view.set':
			if ('map' in p) state.map = mapDefaults(p.map);
			if ('drawings' in p) state.drawings = p.drawings ?? [];
			state.tokens = p.tokens ?? {};
			state.visibility = p.visibility ?? [];
			state.exploration = p.exploration ?? [];
			state.assets = p.assets ?? {};
			state.fog = p.fog ?? state.fog;
			state.pending = {};
			break;
		case 'drawing.add':
			state.drawings = [...state.drawings, p];
			break;
		case 'drawing.remove':
			state.drawings = state.drawings.filter((d) => d.id !== p.id);
			break;
		case 'drawing.move':
			state.drawings = state.drawings.map((d) => (d.id === p.id ? movedDrawing(d, p.dx, p.dy) : d));
			break;
		case 'drawing.clear':
			state.drawings = p.mine ? state.drawings.filter((d) => d.owner !== p.owner) : [];
			break;
		case 'map.set': {
			// A map asset brings its walls (task 382).
			const { walls, ...map } = p;
			state.map = mapDefaults(map);
			state.drawings = [];
			state.walls = walls ?? [];
			state.exploration = [];
			state.visibility = [];
			state.measurements = [];
			state.pointers = [];
			break;
		}
		case 'map.settings':
			state.map = mapDefaults(p);
			break;
		case 'combat.set':
			state.combat = p;
			state.combatError = '';
			break;
		default:
			state.needsSync = true;
			return false;
	}
	state.rev = event.rev;
	return true;
}
export function receiveMeasurement(state: State, measurement: Measurement) {
	state.measurements = [...state.measurements.filter((item) => item.id !== measurement.id), measurement];
}
export function receivePointer(state: State, pointer: Pointer) {
	state.pointers = [...state.pointers.filter((item) => item.id !== pointer.id), pointer];
}
export function clearPointer(state: State, id: string) {
	state.pointers = state.pointers.filter((item) => item.id !== id);
}
let pingCount = 0;
export function receivePing(state: State, ping: Omit<Ping, 'id'>) {
	const { account, name, x, y, focus } = ping;
	state.ping = { id: ++pingCount, account, name, x, y, focus: !!focus };
}
// A pointer fades over its last 0.5 s and goes away 2 s after its last update (ms).
export const pointerAlpha = (age: number) => Math.max(0, Math.min(1, (2000 - age) / 500));
// The trail keeps the last 12 positions.
export const pushTrail = (trail: number[][], p: number[]) => [...trail, p].slice(-12);
// A ping shows for 1.5 s: three rings expand one after another, or one static ring with reduced motion.
// Each ring has a screen radius in px and an alpha.
export function pingRings(age: number, reduced: boolean) {
	if (age < 0 || age >= 1500) return [];
	if (reduced) return [{ r: 32, alpha: 1 }];
	return [0, 250, 500].flatMap((delay) => {
		const t = (age - delay) / 1000;
		return t < 0 || t > 1 ? [] : [{ r: 8 + 56 * t, alpha: 1 - t }];
	});
}
// A line measurement holds at most this many points (the server limit).
export const maxMeasurePoints = 8;
// The distance label, such as "30 ft · 6 sq".
export function measureLabel(feet: number, feetPerGrid: number) {
	const n = (v: number) => String(Math.round(v * 10) / 10);
	return `${n(feet)} ft · ${n(feet / (feetPerGrid || 5))} sq`;
}
// The resize label of a spell effect, such as "20 ft radius" for 8 squares at 5 ft.
export function radiusLabel(size: number, feetPerGrid: number) {
	return `${Math.round(((size * (feetPerGrid || 5)) / 2) * 10) / 10} ft radius`;
}
// Feet along a path of map points, by the server rule: centre cells, diagonals cost 1, 2, 1, 2 squares.
export function pathFeet(map: MapData, points: number[][]) {
	const cell = (v: number, offset = 0) => Math.floor((v - offset) / map.grid);
	let squares = 0;
	for (let i = 1; i < points.length; i++) {
		const dx = Math.abs(cell(points[i][0], map.gridOffsetX) - cell(points[i - 1][0], map.gridOffsetX)),
			dy = Math.abs(cell(points[i][1], map.gridOffsetY) - cell(points[i - 1][1], map.gridOffsetY));
		squares += Math.max(dx, dy) + Math.floor(Math.min(dx, dy) / 2);
	}
	return squares * (map.feetPerGrid || 5);
}
/** Light, vision, and aura sizes in feet. The server stores squares. */
export const lightPresets = [
	{ label: 'Off', feet: 0 },
	{ label: 'Candle', feet: 5 },
	{ label: 'Torch', feet: 20 },
	{ label: 'Lantern', feet: 30 }
];
export const visionPresets = [
	{ label: 'Normal', feet: 0 },
	{ label: 'Darkvision', feet: 60 },
	{ label: 'Darkvision', feet: 120 }
];
export const auraPresets = [10, 15, 30];
export const auraColors = [
	{ name: 'Gold', color: '#ffcc66' },
	{ name: 'Red', color: '#e5484d' },
	{ name: 'Green', color: '#30a46c' },
	{ name: 'Blue', color: '#3e63dd' },
	{ name: 'Violet', color: '#8e4ec6' },
	{ name: 'White', color: '#f5f5f5' }
];
/** The server limits (backend/room/state.go). */
export const maxRadius = 60;
export const maxAuras = 4;
export const feetToSquares = (map: Pick<MapData, 'feetPerGrid'>, feet: number) =>
	feet / (map.feetPerGrid || 5);
export const squaresToFeet = (map: Pick<MapData, 'feetPerGrid'>, squares: number) =>
	squares * (map.feetPerGrid || 5);
/** The preset whose size equals `squares` on this map, or undefined for a custom size. */
export function matchPreset<T extends { feet: number }>(
	map: Pick<MapData, 'feetPerGrid'>,
	presets: T[],
	squares: number
) {
	return presets.find((p) => feetToSquares(map, p.feet) === squares);
}
// Adds a waypoint unless it is within `gap` of the last one or the line is full. Returns the same list then.
export function addWaypoint(points: number[][], p: number[], gap: number) {
	const last = points[points.length - 1];
	if (points.length >= maxMeasurePoints - 1 || (last && Math.hypot(p[0] - last[0], p[1] - last[1]) < gap))
		return points;
	return [...points, p];
}
// Each owner gets one of six colors from app.css (--owner-1 to --owner-6), stable for the name.
export const ownerColors = 6;
export function ownerColor(name: string) {
	let h = 0;
	for (const c of name) h = (h * 31 + c.codePointAt(0)!) >>> 0;
	return `--owner-${(h % ownerColors) + 1}`;
}
export function clearMeasurement(state: State, id: string) {
	state.measurements = state.measurements.filter((item) => item.id !== id);
}
export function moveToken(state: State, id: string, x: number, y: number) {
	const token = state.tokens[id];
	if (!token) return;
	state.pending[id] ??= { ...token };
	Object.assign(token, { x, y });
}
export function rejectPending(state: State) {
	for (const [id, token] of Object.entries(state.pending)) if (state.tokens[id]) state.tokens[id] = token;
	state.pending = {};
}
/** Returns `base`, or `base N` with the lowest N from 2 that no token uses yet. */
export function uniqueName(base: string, tokens: Pick<Token, 'name'>[]) {
	const taken = new Set(tokens.map((token) => token.name));
	if (!taken.has(base)) return base;
	let n = 2;
	while (taken.has(`${base} ${n}`)) n++;
	return `${base} ${n}`;
}
/** Returns the center of the size × size cell footprint nearest a map point, or the point when snap is off. The server's place() snaps the same way. */
export function dropCell(map: MapData, x: number, y: number, size = 1) {
	if (map.snap === false) return { x, y };
	const g = map.grid > 0 ? map.grid : 70,
		half = (size * g) / 2,
		axis = (v: number, bound: number, offset: number) => {
			const last = Math.floor((bound - offset - size * g) / g);
			return offset + Math.max(0, Math.min(Math.floor((v - offset - half) / g + 0.5), last)) * g + half;
		};
	return { x: axis(x, map.width, map.gridOffsetX ?? 0), y: axis(y, map.height, map.gridOffsetY ?? 0) };
}
/** Returns the cell nearest a map point that no placed prop or effect covers, searched ring by ring. */
export function freeCell(
	map: MapData,
	x: number,
	y: number,
	placed: { x: number; y: number; size: number }[]
) {
	const g = map.grid > 0 ? map.grid : 70,
		start = dropCell(map, x, y),
		rings = Math.ceil(Math.max(map.width, map.height) / g),
		free = (c: { x: number; y: number }) =>
			placed.every(
				(p) => Math.max(Math.abs(c.x - p.x), Math.abs(c.y - p.y)) >= ((p.size + 1) * g) / 2 - 1e-6
			);
	let best = start,
		distance = Infinity;
	for (let r = 0; r <= rings && r * g < distance; r++)
		for (let i = -r; i <= r; i++)
			for (let j = -r; j <= r; j++) {
				if (Math.max(Math.abs(i), Math.abs(j)) !== r) continue;
				const c = dropCell(map, start.x + i * g, start.y + j * g),
					d = Math.hypot(c.x - start.x, c.y - start.y);
				if (d < distance && free(c)) [best, distance] = [c, d];
			}
	return best;
}
/** Returns the grid corner or cell edge midpoint nearest a map point, clamped to the map. */
export function snapPoint(map: MapData, x: number, y: number): [number, number] {
	const g = map.grid > 0 ? map.grid : 70,
		near = (v: number, offset: number, mid: number) =>
			offset + (Math.round((v - offset) / g - mid) + mid) * g,
		points = [
			[0, 0],
			[0.5, 0],
			[0, 0.5]
		].map(([mx, my]) => [near(x, map.gridOffsetX ?? 0, mx), near(y, map.gridOffsetY ?? 0, my)]),
		[px, py] = points.reduce((a, b) =>
			Math.hypot(b[0] - x, b[1] - y) < Math.hypot(a[0] - x, a[1] - y) ? b : a
		);
	return [Math.max(0, Math.min(map.width, px)), Math.max(0, Math.min(map.height, py))];
}
/** Distance from a point to the segment from (x1, y1) to (x2, y2). */
function segmentDistance(x: number, y: number, x1: number, y1: number, x2: number, y2: number) {
	const l = (x2 - x1) ** 2 + (y2 - y1) ** 2,
		t = l ? Math.max(0, Math.min(1, ((x - x1) * (x2 - x1) + (y - y1) * (y2 - y1)) / l)) : 0;
	return Math.hypot(x - x1 - t * (x2 - x1), y - y1 - t * (y2 - y1));
}
/** Id of the topmost wall within `reach` of a map point, or null. */
export function wallAt(walls: Wall[], x: number, y: number, reach: number) {
	for (let i = walls.length - 1; i >= 0; i--) {
		const { x1, y1, x2, y2 } = walls[i];
		if (segmentDistance(x, y, x1, y1, x2, y2) <= reach) return walls[i].id;
	}
	return null;
}
/** A drawing shifted by (dx, dy). */
export const movedDrawing = (d: Drawing, dx: number, dy: number): Drawing => ({
	...d,
	...(d.points ? { points: d.points.map(([x, y]) => [x + dx, y + dy]) } : {}),
	...(d.kind === 'text' ? { x: (d.x ?? 0) + dx, y: (d.y ?? 0) + dy } : {})
});
/** Map-space box around a drawing. A note's box is estimated from its text length. */
export function drawingBox(d: Drawing) {
	if (d.kind === 'text') {
		const x = d.x ?? 0,
			y = d.y ?? 0;
		return {
			left: x,
			top: y,
			right: x + (d.text ?? '').length * noteSize * 0.6,
			bottom: y + noteSize * 1.25
		};
	}
	const pts = d.points ?? [[0, 0]];
	if (d.kind === 'circle') {
		const [[cx, cy], [ex, ey] = [cx, cy]] = pts,
			r = Math.hypot(ex - cx, ey - cy);
		return { left: cx - r, top: cy - r, right: cx + r, bottom: cy + r };
	}
	const xs = pts.map((q) => q[0]),
		ys = pts.map((q) => q[1]);
	return { left: Math.min(...xs), top: Math.min(...ys), right: Math.max(...xs), bottom: Math.max(...ys) };
}
/**
 * Id of the topmost drawing under a map point, or null. Strokes, lines, and shape outlines hit within
 * `reach` plus half the pen width. A note hits inside its box. `can` skips drawings the user may not change.
 */
export function drawingAt(
	drawings: Drawing[],
	x: number,
	y: number,
	reach: number,
	can: (d: Drawing) => boolean = () => true
) {
	for (let i = drawings.length - 1; i >= 0; i--) {
		const d = drawings[i];
		if (!can(d)) continue;
		const r = reach + (d.width ?? 0) / 2,
			b = drawingBox(d),
			pts = d.points ?? [];
		let hit = false;
		if (d.kind === 'text') hit = x >= b.left && x <= b.right && y >= b.top && y <= b.bottom;
		else if (d.kind === 'circle')
			hit = Math.abs(Math.hypot(x - pts[0][0], y - pts[0][1]) - (b.right - b.left) / 2) <= r;
		else {
			const path =
				d.kind === 'rect'
					? [
							[b.left, b.top],
							[b.right, b.top],
							[b.right, b.bottom],
							[b.left, b.bottom],
							[b.left, b.top]
						]
					: pts;
			for (let j = 1; j < path.length && !hit; j++)
				hit = segmentDistance(x, y, path[j - 1][0], path[j - 1][1], path[j][0], path[j][1]) <= r;
		}
		if (hit) return d.id;
	}
	return null;
}
/** What a token tile asks the canvas to add. */
export type TokenRequest = { name: string; image: string; asset_id?: string };
/** A `token.add` payload with default stats. `free` asks the server for the nearest empty cell. */
export const newToken = (request: TokenRequest, x: number, y: number, free = false) => ({
	id: newId(),
	name: request.name,
	x,
	y,
	...(free ? { free: true } : {}),
	hidden: false,
	image: request.image,
	...(request.asset_id ? { asset_id: request.asset_id } : {}),
	currentHp: 10,
	maxHp: 10,
	lightRadius: 0,
	visionRadius: 0,
	auras: []
});

// rowRuns merges cells that touch along a row into runs, so the fog draws one rectangle per run.
export function rowRuns(cells: Cell[]) {
	const sorted = cells.map(({ x, y }) => ({ x, y })).sort((a, b) => a.y - b.y || a.x - b.x);
	const runs: { x: number; y: number; w: number }[] = [];
	for (const { x, y } of sorted) {
		const last = runs.at(-1);
		if (last && last.y === y && last.x + last.w === x) last.w++;
		else runs.push({ x, y, w: 1 });
	}
	return runs;
}
