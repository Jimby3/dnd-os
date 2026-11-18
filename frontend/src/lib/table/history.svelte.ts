import type { Drawing, State, Token } from './state';

// Client-side undo/redo of the user's own fog, wall, and drawing adds and removes, drawing moves
// and clears, and of the DM's token deletes. Undo re-sends the inverse message. The server needs no change.
type Coll = 'fog' | 'wall' | 'drawing';
// `expect` is the presence the last send should produce. It stays set until local state shows it,
// so an undo before the server echo still applies instead of looking stale.
type Entry = { expect?: boolean } & (
	| { op: 'add' | 'remove'; coll: Coll; obj: { id: string } }
	| { op: 'move'; coll: 'drawing'; obj: { id: string }; dx: number; dy: number }
	| { op: 'remove'; coll: 'tokens'; tokens: Token[] }
	| { op: 'remove'; coll: 'drawings'; drawings: Drawing[] }
);
const list = (s: State, c: Coll): { id: string }[] =>
	c === 'wall' ? s.walls : c === 'fog' ? s.fog : s.drawings;

export class History {
	#undo = $state<Entry[]>([]);
	#redo = $state<Entry[]>([]);
	#send: (type: string, payload: unknown) => void;
	#state: () => State;
	/** Changes when a role change reconnects the table. */
	tokens: boolean;
	#account: string;
	canUndo = $derived(this.#undo.length > 0);
	canRedo = $derived(this.#redo.length > 0);

	/** `tokens` records token deletes. Only the DM can re-add a token. `account` names the user's drawings. */
	constructor(
		send: (type: string, payload: unknown) => void,
		state: () => State,
		tokens = false,
		account = ''
	) {
		this.#send = send;
		this.#state = state;
		this.tokens = tokens;
		this.#account = account;
	}

	#find = (e: Entry) =>
		e.coll === 'tokens'
			? e.tokens.find((t) => this.#state().tokens[t.id])
			: e.coll === 'drawings'
				? e.drawings.find((d) => this.#has(d.id))
				: list(this.#state(), e.coll).find((o) => o.id === e.obj.id);
	#has = (id: string) => this.#state().drawings.some((d) => d.id === id);

	// Clears `expect` on entries whose sent change has reached local state. Call it after each state change.
	sync = () => {
		for (const e of [...this.#undo, ...this.#redo])
			if (e.expect !== undefined && !!this.#find(e) === e.expect) e.expect = undefined;
	};

	#push(e: Entry) {
		if (e.op !== 'move') e.expect = e.op === 'add';
		this.#undo.push(e);
		this.#redo = [];
		this.sync();
	}

	// Sends the message and records it when it is a tracked add or remove.
	send = (type: string, payload: unknown) => {
		// A new map or cleared fog makes older entries stale.
		if (type === 'map.set' || type === 'fog.clear') this.#undo = this.#redo = [];
		if (type === 'tokens.remove' && this.tokens) {
			const all = this.#state().tokens,
				tokens = (payload as { ids: string[] }).ids.flatMap((id) => (all[id] ? [{ ...all[id] }] : []));
			this.#send(type, payload);
			this.#push({ op: 'remove', coll: 'tokens', tokens });
			return;
		}
		if (type === 'drawing.move') {
			const { id, dx, dy } = payload as { id: string; dx: number; dy: number };
			this.#send(type, payload);
			this.#push({ op: 'move', coll: 'drawing', obj: { id }, dx, dy });
			return;
		}
		if (type === 'drawing.clear') {
			const mine = (payload as { mine: boolean }).mine,
				drawings = this.#state().drawings.filter((d) => !mine || d.owner === this.#account);
			this.#send(type, payload);
			if (drawings.length)
				this.#push({ op: 'remove', coll: 'drawings', drawings: drawings.map((d) => ({ ...d })) });
			return;
		}
		const m = /^(fog|wall|drawing)\.(add|remove)$/.exec(type);
		const coll = m?.[1] as Coll,
			op = m?.[2] as 'add' | 'remove';
		// Look up a removed object before the server drops it.
		const obj = !m
			? null
			: op === 'add'
				? (payload as { id: string })
				: this.#find({ op, coll, obj: payload as { id: string } });
		this.#send(type, payload);
		if (obj) this.#push({ op, coll, obj: { ...obj } });
	};

	// Applies the opposite of an entry. Returns false when the target is already gone or back.
	#apply(e: Entry, inverse: boolean) {
		if (e.op === 'move') {
			if (!this.#find(e)) return false;
			const sign = inverse ? -1 : 1;
			this.#send('drawing.move', { id: e.obj.id, dx: sign * e.dx, dy: sign * e.dy });
			return true;
		}
		const add = (e.op === 'add') !== inverse,
			pending = e.expect !== undefined;
		if (!pending && !!this.#find(e) === add) return false;
		e.expect = add;
		if (e.coll === 'tokens') {
			if (add) for (const t of e.tokens) this.#send('token.add', t);
			else this.#send('tokens.remove', { ids: e.tokens.map((t) => t.id) });
			return true;
		}
		if (e.coll === 'drawings') {
			// shortcut: a re-added drawing belongs to the sender, so a DM undo of "Clear all" takes over players' drawings.
			for (const d of e.drawings)
				if (pending || this.#has(d.id) !== add)
					this.#send(add ? 'drawing.add' : 'drawing.remove', add ? d : { id: d.id });
			return true;
		}
		this.#send(`${e.coll}.${add ? 'add' : 'remove'}`, add ? e.obj : { id: e.obj.id });
		return true;
	}

	undo = () => {
		this.sync();
		for (let e = this.#undo.pop(); e; e = this.#undo.pop())
			if (this.#apply(e, true)) {
				this.#redo.push(e);
				return this.sync();
			}
	};

	redo = () => {
		this.sync();
		for (let e = this.#redo.pop(); e; e = this.#redo.pop())
			if (this.#apply(e, false)) {
				this.#undo.push(e);
				return this.sync();
			}
	};
}
