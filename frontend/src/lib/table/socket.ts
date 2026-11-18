import {
	applyEvent,
	applySnapshot,
	clearMeasurement,
	clearPointer,
	receivePing,
	emptyState,
	receiveChatHistory,
	receiveChatMessage,
	receiveError,
	receiveHistory,
	receiveMeasurement,
	receivePointer,
	receiveRoll,
	receiveSecret,
	rejectPending,
	type State
} from './state';

/** Socket URL for the page origin. `override` wins. HTTPS pages use the same-origin `/ws` (tunnel route). */
export function tableSocketURL(
	location: Pick<Location, 'protocol' | 'host' | 'hostname'>,
	override = '',
	port = '3111'
) {
	if (override) return override;
	return location.protocol === 'https:'
		? `wss://${location.host}/ws`
		: `ws://${location.hostname}:${port}/ws`;
}

export const revokedCode = 4001;

/** What to do after a close. `retryIn` null: stop. A number: reconnect after that many ms. Undefined: back off. */
export function closeAction(event: Pick<CloseEvent, 'code' | 'reason'>): {
	reason?: string;
	retryIn?: number | null;
} {
	if (event.code !== revokedCode) return {};
	return event.reason === 'removed'
		? { reason: 'removed', retryIn: null }
		: { reason: event.reason, retryIn: 0 };
}

export function connectTable(
	campaign: string,
	onChange: (state: State) => void,
	override = '',
	// Called when the socket drops, and with each server error.
	events: {
		onClose?: () => void;
		// The server ended this socket (close code 4001): "removed" or "role". "removed" does not reconnect. "role" reconnects at once.
		onRevoked?: (reason: string) => void;
		onError?: (error: { for?: string; error?: string }) => void;
		// Called with the change type of each accepted event.
		onEvent?: (type: string) => void;
	} = {},
	port = '3111'
) {
	const state = emptyState();
	let socket: WebSocket | undefined;
	let stopped = false;
	let delay = 1000;
	let timer: ReturnType<typeof setTimeout>;
	const outgoing: string[] = [];
	const connect = () => {
		const url = new URL(tableSocketURL(window.location, override, port));
		url.searchParams.set('campaign', campaign);
		socket = new WebSocket(url);
		socket.onopen = () => {
			delay = 1000;
			while (outgoing.length) socket?.send(outgoing.shift()!);
		};
		socket.onmessage = (message) => {
			const data = JSON.parse(message.data);
			if (data.type === 'snapshot')
				applySnapshot(state, {
					...(data.state ?? data),
					rolls: data.rolls ?? [],
					moreRolls: data.more_rolls ?? false,
					messages: data.messages ?? [],
					moreMessages: data.more_messages ?? false,
					perms: data.perms ?? {}
				});
			else if (data.type === 'dice.roll') receiveRoll(state, data.roll);
			else if (data.type === 'measure.set') receiveMeasurement(state, data.measurement);
			else if (data.type === 'measure.clear') clearMeasurement(state, data.id);
			else if (data.type === 'pointer.set') receivePointer(state, data.pointer);
			else if (data.type === 'pointer.clear') clearPointer(state, data.id);
			else if (data.type === 'pointer.ping') receivePing(state, data);
			else if (data.type === 'dice.secret') receiveSecret(state, data.roller_name);
			else if (data.type === 'dice.history') receiveHistory(state, data.rolls ?? [], !!data.more);
			else if (data.type === 'chat.message') receiveChatMessage(state, data.message);
			else if (data.type === 'chat.history') receiveChatHistory(state, data.messages ?? [], !!data.more);
			else if (data.type === 'perms') state.perms = data.perms ?? {};
			// The Scenes drawer listens for this and reloads its list.
			else if (data.type === 'scenes.changed') window.dispatchEvent(new Event('table-scenes'));
			else if (data.type === 'event') {
				if (!applyEvent(state, { ...data.change, rev: data.rev })) send('sync', {});
				events.onEvent?.(data.change?.type);
			} else if (data.type === 'error') {
				rejectPending(state);
				receiveError(state, data);
				events.onError?.(data);
			}
			if (data.type === 'snapshot') state.lastRoll = null;
			onChange(state);
		};
		socket.onclose = (event) => {
			if (stopped) return;
			events.onClose?.();
			const next = closeAction(event);
			if (next.reason) events.onRevoked?.(next.reason);
			if (next.retryIn === null) {
				stopped = true;
				return;
			}
			timer = setTimeout(connect, next.retryIn ?? delay);
			if (next.retryIn === undefined) delay = Math.min(10000, delay * 2);
		};
	};
	const send = (type: string, payload: unknown) => {
		if (type === 'dice.roll') state.rollError = '';
		if (type.startsWith('chat.')) state.chatError = '';
		const data = JSON.stringify({ type, payload });
		if (socket?.readyState === WebSocket.OPEN) socket.send(data);
		else outgoing.push(data);
	};
	connect();
	return {
		state,
		send,
		close: () => {
			stopped = true;
			clearTimeout(timer);
			socket?.close();
		}
	};
}
