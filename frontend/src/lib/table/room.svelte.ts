import { connectTable } from './socket';
import { emptyState, type State } from './state';
import { toast } from './toast.svelte';

// One live table room: server state, connection status, and local selection.
export class Room {
	state: State = $state(emptyState());
	connected = $state(false);
	/** True after the owner removed this account. The socket does not reconnect. */
	removed = $state(false);
	/** Called after a role change closed the socket. The socket reconnects at once. */
	onRoleChange?: () => void;
	/** Selected token ids. Ids of tokens that left the view drop out of `selection`. */
	selected = $state<string[]>([]);
	selection = $derived(this.selected.filter((id) => this.state.tokens[id]));
	selectedId = $derived(this.selection.length === 1 ? this.selection[0] : null);
	lastFogId = $state<string | null>(null);
	selectedFogId = $state<string | null>(null);
	selectFogMode = $state(false);
	selectedWallId = $state<string | null>(null);
	selectedDrawingId = $state<string | null>(null);
	hoveredFogId = $state<string | null>(null);
	hoveredCombatTokenId = $state<string | null>(null);
	selectedToken = $derived(this.selectedId ? this.state.tokens[this.selectedId] : undefined);
	#api?: ReturnType<typeof connectTable>;
	#campaignId: string;
	#wsURL?: string;
	#wsPort?: string;
	// Success toasts waiting for the server's answer, by message type.
	#confirm = {} as Record<string, string[]>;

	constructor(campaignId: string, wsURL?: string, wsPort?: string) {
		this.#campaignId = campaignId;
		this.#wsURL = wsURL;
		this.#wsPort = wsPort;
	}

	send = (type: string, payload: unknown) => {
		const id = (payload as { id?: string }).id ?? null;
		if (type === 'fog.add') this.lastFogId = id;
		if (type === 'fog.remove' && id === this.selectedFogId) this.selectedFogId = null;
		if (type === 'fog.clear') this.selectedFogId = null;
		if (type === 'wall.remove' && id === this.selectedWallId) this.selectedWallId = null;
		this.#api?.send(type, payload);
	};

	// Sends the message and shows `message` only when the server accepts it. A rejection shows the error toast alone.
	// shortcut: matches by message type (the protocol has no request ID), so a same-type event from another client may confirm early.
	sendConfirmed = (type: string, payload: unknown, message: string) => {
		(this.#confirm[type] ??= []).push(message);
		this.send(type, payload);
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
				onRevoked: (reason) => (reason === 'removed' ? (this.removed = true) : this.onRoleChange?.()),
				// Dice and chat show their errors where the user acts. Every other server error is a toast.
				onEvent: (type) => {
					const message = this.#confirm[type]?.shift();
					if (message) toast(message);
				},
				onError: (error) => {
					this.#confirm[error.for ?? '']?.shift();
					if (!error.for?.startsWith('dice.') && !error.for?.startsWith('chat.'))
						toast(error.error ?? 'The table could not do that.', 'error');
				}
			},
			this.#wsPort
		);
		return () => this.#api?.close();
	}
}

export const createRoom = (campaignId: string, wsURL?: string, wsPort?: string) =>
	new Room(campaignId, wsURL, wsPort);
