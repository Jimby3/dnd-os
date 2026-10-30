export type MapData = { url: string; width: number; height: number; grid: number };
export type Token = { id: string; name: string; x: number; y: number; hidden: boolean; image?: string };
export type Fog = { id: string; mode: 'reveal' | 'hide'; shape: 'rect' | 'poly'; points: number[][] };
export type Condition = { label: string; rounds: number };
export type CombatEntry = { id: string; name: string; init: number; tokenId?: string; hidden: boolean; owner: string; conditions: Condition[] };
export type Combat = { round: number; active: string; masked?: boolean; entries: CombatEntry[] };
export type DiceRoll = { id: string; roller_account_id: string; roller_name: string; expression: string; dice: number[]; modifier: number; total: number; created_at: string };
export type State = { rev: number; map: MapData | null; tokens: Record<string, Token>; fog: Fog[]; combat: Combat; rolls: DiceRoll[]; lastRoll: DiceRoll | null; rollError: string; needsSync: boolean; pending: Record<string, Token> };
export type Event = { type: string; rev: number; payload: any };
export const emptyState = (): State => ({ rev: 0, map: null, tokens: {}, fog: [], combat: { round: 0, active: '', entries: [] }, rolls: [], lastRoll: null, rollError: '', needsSync: false, pending: {} });
export function newId() {
	const bytes = crypto.getRandomValues(new Uint8Array(16));
	bytes[6] = (bytes[6] & 0x0f) | 0x40;
	bytes[8] = (bytes[8] & 0x3f) | 0x80;
	const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, '0')).join('');
	return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`;
}
export function applySnapshot(state: State, snapshot: Partial<State>) {
	state.rev = snapshot.rev ?? 0;
	state.map = snapshot.map ?? null;
	state.tokens = snapshot.tokens ?? {};
	state.fog = snapshot.fog ?? [];
	state.combat = snapshot.combat ?? { round: 0, active: '', entries: [] };
	state.rolls = snapshot.rolls ?? [];
	state.lastRoll = null;
	state.rollError = '';
	state.pending = {};
	state.needsSync = false;
}
export function receiveRoll(state: State, roll: DiceRoll) {
	state.rolls = [...state.rolls, roll].slice(-50);
	state.lastRoll = roll;
	state.rollError = '';
}
export function applyEvent(state: State, event: Event): boolean {
	if (event.rev !== state.rev + 1) { state.needsSync = true; return false; }
	const p = event.payload;
	switch (event.type) {
		case 'token.add': state.tokens[p.id] = p; break;
		case 'token.move': if (state.tokens[p.id]) Object.assign(state.tokens[p.id], { x: p.x, y: p.y }); delete state.pending[p.id]; break;
		case 'token.update': if (state.tokens[p.id]) Object.assign(state.tokens[p.id], p); break;
		case 'token.remove': delete state.tokens[p.id]; delete state.pending[p.id]; break;
		case 'fog.add': state.fog.push(p); break;
		case 'fog.clear': state.fog = []; break;
		case 'map.set': state.map = p; break;
		case 'combat.set': state.combat = p; break;
		default: state.needsSync = true; return false;
	}
	state.rev = event.rev;
	return true;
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
