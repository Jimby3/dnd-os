import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { modifiers } from './modifiers.ts';
import { SheetStore, type Sheet } from './sheet.svelte.ts';

const abilities = {
	strength: 10,
	dexterity: 10,
	constitution: 10,
	intelligence: 10,
	wisdom: 10,
	charisma: 10
};
const sheet = (): Sheet => {
	const data = {
		version: 1,
		name: 'Hero',
		level: 1,
		abilities: { ...abilities },
		attacks: [{ name: 'Sword' }, { name: 'Bow' }]
	};
	return {
		id: 's1',
		owner_account_id: 'o',
		campaign_id: null,
		rules_version: 2024,
		data,
		modifiers: modifiers(data),
		revision: 1,
		archived_at: null
	};
};
const reply = (status: number, body: object) => new Response(JSON.stringify(body), { status });

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

function setup(answers: (() => Response)[]) {
	const fetchMock = vi.fn(async () => answers.shift()!());
	return { fetchMock, store: new SheetStore(sheet(), { fetch: fetchMock as never }) };
}
const ok =
	(revision: number, dex = 10) =>
	() =>
		reply(200, { revision, modifiers: modifiers({ level: 1, abilities: { ...abilities, dexterity: dex } }) });

describe('SheetStore', () => {
	it('collapses edits into one PUT with the current revision', async () => {
		const { store, fetchMock } = setup([ok(2)]);
		for (const n of [11, 12, 13]) {
			store.data.abilities.strength = n;
			store.touch();
			await vi.advanceTimersByTimeAsync(300);
		}
		expect(fetchMock).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(700);
		expect(fetchMock).toHaveBeenCalledOnce();
		const init = (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1];
		const sent = JSON.parse(init.body as string);
		expect(sent.revision).toBe(1);
		expect(sent.data.abilities.strength).toBe(13);
		expect(store.status).toBe('saved');
		expect(store.revision).toBe(2);
	});

	it('shows the modifier at once and takes the server value after the save', async () => {
		const { store } = setup([ok(2, 16)]);
		store.data.abilities.dexterity = 16;
		store.touch();
		expect(store.modifiers.abilities.dexterity).toBe(3);
		await vi.advanceTimersByTimeAsync(700);
		expect(store.modifiers.abilities.dexterity).toBe(3);
	});

	it('sends an edit made during a save after it, with the new revision', async () => {
		let release!: (r: Response) => void;
		const fetchMock = vi
			.fn()
			.mockImplementationOnce(() => new Promise<Response>((r) => (release = r)))
			.mockImplementationOnce(async () => ok(3)());
		const store = new SheetStore(sheet(), { fetch: fetchMock as never });
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		store.data.name = 'Renamed';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(fetchMock).toHaveBeenCalledTimes(1);
		release(ok(2)());
		await vi.advanceTimersByTimeAsync(0);
		expect(fetchMock).toHaveBeenCalledTimes(2);
		expect(JSON.parse((fetchMock.mock.calls[1][1] as RequestInit).body as string).revision).toBe(2);
		expect(store.revision).toBe(3);
	});

	it('makes a save() call during a running save wait for it', async () => {
		let release!: (r: Response) => void;
		const fetchMock = vi.fn().mockImplementationOnce(() => new Promise<Response>((r) => (release = r)));
		const store = new SheetStore(sheet(), { fetch: fetchMock as never });
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		let done = false;
		const waiting = store.save().then(() => (done = true));
		await vi.advanceTimersByTimeAsync(0);
		expect(done).toBe(false);
		release(ok(2)());
		await waiting;
		expect(store.revision).toBe(2);
		expect(fetchMock).toHaveBeenCalledOnce();
	});

	it('stops saving after a 409 until the latest version is loaded', async () => {
		const latest = sheet();
		latest.revision = 5;
		latest.data.name = 'Theirs';
		const { store, fetchMock } = setup([() => reply(409, { error: 'stale' }), () => reply(200, latest)]);
		store.data.name = 'Mine';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(store.status).toBe('conflict');
		store.touch();
		await vi.advanceTimersByTimeAsync(2000);
		expect(fetchMock).toHaveBeenCalledOnce();
		await store.loadLatest();
		expect(store.data.name).toBe('Theirs');
		expect(store.revision).toBe(5);
		expect(store.status).toBe('idle');
	});

	it('keeps local edits on an error and saves again on Retry', async () => {
		const { store } = setup([() => reply(400, { error: 'invalid sheet' }), ok(2)]);
		store.data.name = 'Kept';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(store.status).toBe('error');
		expect(store.error).toBe('invalid sheet');
		expect(store.data.name).toBe('Kept');
		await store.save();
		expect(store.status).toBe('saved');
	});

	it('removes a row and puts it back with Undo', async () => {
		const { store } = setup([ok(2), ok(3)]);
		store.remove('attacks', 0);
		expect(store.data.attacks!.map((a) => a.name)).toEqual(['Bow']);
		expect(store.removed?.entry.name).toBe('Sword');
		store.undo();
		expect(store.data.attacks!.map((a) => a.name)).toEqual(['Sword', 'Bow']);
		expect(store.removed).toBeNull();
	});

	it('forgets the removed row after the undo window', () => {
		const { store } = setup([]);
		store.remove('attacks', 1);
		vi.advanceTimersByTime(8000);
		expect(store.removed).toBeNull();
	});

	it('keeps an unnamed row with edits dirty until it has a name and saves', async () => {
		const { store, fetchMock } = setup([ok(2), ok(3)]);
		store.data.attacks!.push({ name: '', detail: 'Keep this note' });
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		const init = (fetchMock.mock.calls[0] as unknown as [string, RequestInit])[1];
		expect(JSON.parse(init.body as string).data.attacks).toHaveLength(2);
		expect(store.data.attacks).toHaveLength(3);
		expect(store.dirty).toBe(true);
		store.data.attacks![2].name = 'Spear';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(store.dirty).toBe(false);
	});

	it('does not send bad dice and reports an error until they are fixed', async () => {
		const { store, fetchMock } = setup([ok(2)]);
		store.data.attacks![0].dice = '1d7';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(fetchMock).not.toHaveBeenCalled();
		expect(store.status).toBe('error');
		store.data.attacks![0].dice = '1d8+3';
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(fetchMock).toHaveBeenCalledOnce();
		expect(store.status).toBe('saved');
	});

	it('never saves a draft, and clean() drops rows with no name', async () => {
		const fetchMock = vi.fn();
		const store = new SheetStore(sheet(), { fetch: fetchMock as never, draft: true });
		store.data.attacks!.push({ name: '' });
		store.touch();
		await vi.advanceTimersByTimeAsync(2000);
		expect(fetchMock).not.toHaveBeenCalled();
		expect(store.clean().attacks).toHaveLength(2);
	});

	it('is dirty from an edit until its save lands', async () => {
		const { store } = setup([ok(2)]);
		expect(store.dirty).toBe(false);
		store.data.abilities.strength = 12;
		store.touch();
		expect(store.dirty).toBe(true);
		await vi.advanceTimersByTimeAsync(700);
		expect(store.status).toBe('saved');
		expect(store.dirty).toBe(false);
	});

	it('stays dirty after a conflict until loadLatest', async () => {
		const { store } = setup([() => reply(409, {}), () => reply(200, sheet())]);
		store.data.abilities.strength = 12;
		store.touch();
		await vi.advanceTimersByTimeAsync(700);
		expect(store.status).toBe('conflict');
		expect(store.dirty).toBe(true);
		await store.loadLatest();
		expect(store.dirty).toBe(false);
	});
});
