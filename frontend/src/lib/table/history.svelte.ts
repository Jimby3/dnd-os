import type { State, Token } from './state';

// Client-side undo/redo of the user's own fog, wall, and drawing adds and removes,
// and of the DM's token deletes. Undo re-sends the inverse message. The server needs no change.
type Coll = 'fog' | 'wall' | 'drawing';
type Entry =
	| { op: 'add' | 'remove'; coll: Coll; obj: { id: string } }
	| { op: 'remove'; coll: 'tokens'; tokens: Token[] };
const list = (s: State, c: Coll): { id: string }[] =>
	c === 'wall' ? s.walls : c === 'fog' ? s.fog : s.drawings;

export class History {
	#undo = $state<Entry[]>([]);
	#redo = $state<Entry[]>([]);
	#send: (type: string, payload: unknown) => void;
	#state: () => State;
	#tokens: boolean;
	canUndo = $derived(this.#undo.length > 0);
	canRedo = $derived(this.#redo.length > 0);

	/** `tokens` records token deletes. Only the DM can re-add a token. */
	constructor(send: (type: string, payload: unknown) => void, state: () => State, tokens = false) {
		this.#send = send;
		this.#state = state;
		this.#tokens = tokens;
	}

	#find = (e: Entry) =>
		e.coll === 'tokens'
			? e.tokens.find((t) => this.#state().tokens[t.id])
			: list(this.#state(), e.coll).find((o) => o.id === e.obj.id);

	// Sends the message and records it when it is a tracked add or remove.
	send = (type: string, payload: unknown) => {
		// A new map or cleared fog makes older entries stale.
		if (type === 'map.set' || type === 'fog.clear') this.#undo = this.#redo = [];
		if (type === 'tokens.remove' && this.#tokens) {
			const all = this.#state().tokens,
				tokens = (payload as { ids: string[] }).ids.flatMap((id) => (all[id] ? [{ ...all[id] }] : []));
			this.#send(type, payload);
			this.#undo.push({ op: 'remove', coll: 'tokens', tokens });
			this.#redo = [];
			return;
		}
		const m = /^(fog|wall|drawing)\.(add|remove)$/.exec(type);
		const coll = m?.[1] as Coll,
			op = m?.[2] as Entry['op'];
		// Look up a removed object before the server drops it.
		const obj = !m
			? null
			: op === 'add'
				? (payload as { id: string })
				: this.#find({ op, coll, obj: payload as { id: string } });
		this.#send(type, payload);
		if (!obj) return;
		this.#undo.push({ op, coll, obj: { ...obj } });
		this.#redo = [];
	};

	// Applies the opposite of an entry. Returns false when the target is already gone or back.
	#apply(e: Entry, inverse: boolean) {
		const add = (e.op === 'add') !== inverse;
		if (!!this.#find(e) === add) return false;
		if (e.coll === 'tokens') {
			if (add) for (const t of e.tokens) this.#send('token.add', t);
			else this.#send('tokens.remove', { ids: e.tokens.map((t) => t.id) });
			return true;
		}
		this.#send(`${e.coll}.${add ? 'add' : 'remove'}`, add ? e.obj : { id: e.obj.id });
		return true;
	}

	undo = () => {
		for (let e = this.#undo.pop(); e; e = this.#undo.pop())
			if (this.#apply(e, true)) return void this.#redo.push(e);
	};

	redo = () => {
		for (let e = this.#redo.pop(); e; e = this.#redo.pop())
			if (this.#apply(e, false)) return void this.#undo.push(e);
	};
}
