import { connectTable } from './socket';
import { emptyState, type State } from './state';
import { toast } from './toast.svelte';

// One live table room: server state, connection status, and local selection.
export class Room {
	state: State = $state(emptyState());
	connected = $state(false);
	/** Selected token ids. Ids of tokens that left the view drop out of `selection`. */
	selected = $state<string[]>([]);
	selection = $derived(this.selected.filter((id) => this.state.tokens[id]));
	selectedId = $derived(this.selection.length === 1 ? this.selection[0] : null);
	lastFogId = $state<string | null>(null);
	selectedFogId = $state<string | null>(null);
	selectFogMode = $state(false);
	hoveredFogId = $state<string | null>(null);
	hoveredCombatTokenId = $state<string | null>(null);
	selectedToken = $derived(this.selectedId ? this.state.tokens[this.selectedId] : undefined);
	#api?: ReturnType<typeof connectTable>;
	#campaignId: string;
	#wsURL?: string;

	constructor(campaignId: string, wsURL?: string) {
		this.#campaignId = campaignId;
		this.#wsURL = wsURL;
	}

	send = (type: string, payload: unknown) => {
		const id = (payload as { id?: string }).id ?? null;
		if (type === 'fog.add') this.lastFogId = id;
		if (type === 'fog.remove' && id === this.selectedFogId) this.selectedFogId = null;
		if (type === 'fog.clear') this.selectedFogId = null;
		this.#api?.send(type, payload);
	};

	// Opens the socket. Returns the function that closes it.
	connect() {
		this.#api = connectTable(
			this.#campaignId,
			(next) => {
				this.state = {
					...next,
					tokens: { ...next.tokens },
					fog: [...next.fog],
					drawings: [...next.drawings],
					assets: { ...next.assets },
					pending: { ...next.pending }
				};
				this.connected = true;
			},
			this.#wsURL,
			{
				onClose: () => (this.connected = false),
				// Dice and chat show their errors where the user acts. Every other server error is a toast.
				onError: (error) => {
					if (!error.for?.startsWith('dice.') && !error.for?.startsWith('chat.'))
						toast(error.error ?? 'The table could not do that.', 'error');
				}
			}
		);
		return () => this.#api?.close();
	}
}

export const createRoom = (campaignId: string, wsURL?: string) => new Room(campaignId, wsURL);
