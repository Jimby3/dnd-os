<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import type { ChatMessage } from './state';
	type Member = { account_id: string; display_name: string; role: 'dm' | 'player' };
	let {
		messages,
		more,
		error,
		members,
		accountId,
		canGroup,
		canPrivate,
		send
	}: {
		messages: ChatMessage[];
		more: boolean;
		error: string;
		members: Member[];
		accountId: string;
		canGroup: boolean;
		canPrivate: boolean;
		send: (type: string, payload: unknown) => void;
	} = $props();
	let text = $state('');
	let to = $state<string[]>([]);
	const loadOlder = () => {
		if (messages.length) send('chat.history', { before: messages[0].id });
	};
	const submit = (event: SubmitEvent) => {
		event.preventDefault();
		if (!text.trim() || (to.length ? !canPrivate : !canGroup)) return;
		send('chat.send', { text, to });
		text = '';
	};
</script>

<section aria-label="Campaign chat">
	<h2>Chat</h2>
	{#if more}<Button type="button" onclick={loadOlder}>Load older</Button>{/if}
	<ol aria-live="polite">
		{#each messages as message (message.id)}
			<li>
				<strong>{message.sender_name}</strong>: {message.text}{#if message.to.length}<small>
						Private</small
					>{/if}
			</li>
		{/each}
	</ol>
	<form onsubmit={submit}>
		<label for="chat-message">Message</label>
		<textarea id="chat-message" bind:value={text} maxlength="1000" required></textarea>
		<fieldset>
			<legend>Private recipients</legend>
			{#each members.filter((member) => member.account_id !== accountId) as member (member.account_id)}
				<label
					><input type="checkbox" value={member.account_id} bind:group={to} />
					{member.display_name} ({member.role})</label
				>
			{/each}
		</fieldset>
		<Button type="submit" disabled={to.length ? !canPrivate : !canGroup}
			>Send {to.length ? 'private' : 'to group'}</Button
		>
	</form>
	{#if error}<p role="alert">{error}</p>{/if}
</section>

<style>
	section {
		position: absolute;
		z-index: var(--z-panel);
		top: 5rem;
		right: 1rem;
		width: min(22rem, calc(100vw - 2rem));
		max-height: 65vh;
		overflow: auto;
		padding: 0.75rem;
		border: 1px solid var(--line);
		border-radius: 8px;
		background: var(--paper);
		color: var(--ink);
	}
	ol {
		max-height: 14rem;
		overflow: auto;
		padding-left: 1.5rem;
	}
	textarea {
		display: block;
		width: 100%;
		min-height: 4rem;
	}
	fieldset {
		display: grid;
		max-height: 8rem;
		overflow: auto;
	}
	@media (max-width: 600px) {
		section {
			top: auto;
			right: 0.5rem;
			bottom: 4rem;
			max-height: 45vh;
		}
	}
</style>
