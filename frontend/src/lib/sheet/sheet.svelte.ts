import { ENTRY_LISTS, validDice, type EntryList } from './entries.ts';
import { modifiers, type SheetModifiers } from './modifiers.ts';

export type Entry = { name: string; detail?: string; dice?: string; modifier?: number | null };
export type { EntryList };
export type SheetData = {
	version: number;
	name: string;
	level: number;
	abilities: Record<string, number>;
	save_proficiencies?: Record<string, boolean>;
	skill_proficiencies?: Record<string, number>;
	spell_slots?: Record<string, number>;
	currency?: Record<string, number>;
	classes?: string;
	species?: string;
	background?: string;
	alignment?: string;
	experience?: number;
	armor_class?: number;
	speed?: number;
	initiative_bonus?: number;
	hit_point_maximum?: number;
	hit_points?: number;
	temporary_hit_points?: number;
	hit_dice?: string;
	death_save_successes?: number;
	death_save_failures?: number;
	notes?: string;
} & Partial<Record<EntryList, Entry[]>> &
	Record<string, unknown>;
export type Sheet = {
	id: string;
	owner_account_id: string;
	campaign_id: string | null;
	rules_version: number;
	data: SheetData;
	modifiers: SheetModifiers;
	revision: number;
	archived_at: string | null;
};
export type SaveStatus = 'idle' | 'saving' | 'saved' | 'error' | 'conflict';
type Options = { fetch?: typeof fetch; delay?: number; undoMs?: number; draft?: boolean };

/** One sheet being edited. Every edit schedules one save of the whole sheet with the current revision. */
export class SheetStore {
	data: SheetData = $state() as SheetData;
	revision = $state(0);
	modifiers = $state() as SheetModifiers;
	status: SaveStatus = $state('idle');
	error = $state('');
	/** The row removed last, kept for undo. */
	removed: { list: EntryList; index: number; entry: Entry } | null = $state(null);
	/** True while an edit is not saved yet, or the last save failed. Rolls wait until it is false. */
	get dirty() {
		return (
			this.#edits !== this.#saved ||
			this.status === 'saving' ||
			this.status === 'error' ||
			this.status === 'conflict' ||
			this.incompleteEntries
		);
	}
	get incompleteEntries() {
		return ENTRY_LISTS.some((list) =>
			this.data[list]?.some(
				(entry) => !entry.name?.trim() && (entry.detail || entry.dice || entry.modifier != null)
			)
		);
	}

	readonly id: string;
	readonly rulesVersion: number;
	#fetch: typeof fetch;
	#delay: number;
	#undoMs: number;
	#draft: boolean;
	#timer: ReturnType<typeof setTimeout> | undefined;
	#undoTimer: ReturnType<typeof setTimeout> | undefined;
	#edits = $state(0);
	#saved = $state(0);
	#running: Promise<void> | null = null;

	constructor(sheet: Sheet, options: Options = {}) {
		this.id = sheet.id;
		this.rulesVersion = sheet.rules_version;
		this.data = sheet.data;
		this.revision = sheet.revision;
		this.modifiers = sheet.modifiers;
		this.#fetch = options.fetch ?? ((...args) => fetch(...args));
		this.#delay = options.delay ?? 700;
		this.#undoMs = options.undoMs ?? 8000;
		this.#draft = options.draft ?? false;
	}

	/** Call after any change to `data`. Waits for the last edit, then saves once. */
	touch() {
		this.#edits++;
		this.modifiers = modifiers(this.data);
		// A draft has no row on the server yet. It is sent once, when the person creates the character.
		if (this.#draft || this.status === 'conflict') return;
		clearTimeout(this.#timer);
		this.#timer = setTimeout(() => this.save(), this.#delay);
	}

	/** The sheet as the server takes it. A row that was just added has no name yet and stays on screen only. */
	clean(): SheetData {
		const snapshot = $state.snapshot(this.data) as SheetData;
		const data = { ...snapshot };
		for (const list of ENTRY_LISTS)
			if (snapshot[list]) data[list] = snapshot[list].filter((e) => e.name?.trim());
		return data;
	}

	/** Saves at once. Use it for Retry and before the page closes. Resolves when every pending edit is saved or a save failed. */
	save(): Promise<void> {
		clearTimeout(this.#timer);
		// A caller that waits gets the running save, so it never acts on a revision that is about to change.
		this.#running ??= this.#run().finally(() => (this.#running = null));
		return this.#running;
	}

	async #run() {
		if (this.status === 'conflict' || this.#edits === this.#saved) return;
		// The server rejects bad dice with one message. Stop here and let the field show what to fix.
		if (ENTRY_LISTS.some((list) => this.data[list]?.some((e) => e.dice && !validDice(e.dice)))) {
			this.status = 'error';
			this.error = 'Fix the damage dice (like 1d8+3), then save again.';
			return;
		}
		this.status = 'saving';
		const sent = this.#edits;
		const data = this.clean();
		try {
			const response = await this.#fetch(`/api/characters/${this.id}`, {
				method: 'PUT',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({
					revision: this.revision,
					rules_version: this.rulesVersion,
					data
				})
			});
			const body = await response.json().catch(() => ({}));
			if (response.status === 409) {
				this.status = 'conflict';
			} else if (!response.ok) {
				this.status = 'error';
				this.error = body.error ?? 'The server rejected this sheet.';
			} else {
				this.revision = body.revision;
				this.#saved = sent;
				if (sent === this.#edits) {
					this.modifiers = body.modifiers;
					this.status = 'saved';
				}
			}
		} catch {
			this.status = 'error';
			this.error = 'Could not reach the server.';
		}
		// An edit that landed while this save ran is sent after it, so the revision stays in step.
		if (this.status === 'saved' || this.status === 'saving') {
			if (sent !== this.#edits) await this.#run();
		}
	}

	/** Drops local edits and loads the saved sheet. The answer to a conflict. */
	async loadLatest() {
		clearTimeout(this.#timer);
		const response = await this.#fetch(`/api/characters/${this.id}`);
		if (!response.ok) {
			this.status = 'error';
			this.error = 'Could not load the latest version.';
			return;
		}
		const sheet: Sheet = await response.json();
		this.data = sheet.data;
		this.revision = sheet.revision;
		this.modifiers = sheet.modifiers;
		this.removed = null;
		this.#saved = this.#edits;
		this.status = 'idle';
	}

	remove(list: EntryList, index: number) {
		const [entry] = this.data[list]!.splice(index, 1);
		this.removed = { list, index, entry };
		clearTimeout(this.#undoTimer);
		this.#undoTimer = setTimeout(() => (this.removed = null), this.#undoMs);
		this.touch();
	}

	undo() {
		if (!this.removed) return;
		const { list, index, entry } = this.removed;
		this.data[list]!.splice(index, 0, entry);
		this.removed = null;
		clearTimeout(this.#undoTimer);
		this.touch();
	}
}
