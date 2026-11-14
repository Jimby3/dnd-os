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
	let recipients = $derived(members.filter((member) => member.account_id !== accountId));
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

<section class="chat" aria-label="Campaign chat">
	<h2>Chat</h2>
	{#if more}<Button variant="ghost" size="sm" onclick={loadOlder}>Load older</Button>{/if}
	{#if messages.length}
		<ol aria-live="polite">
			{#each messages as message (message.id)}
				<li class={{ own: message.sender_account_id === accountId }}>
					<p class="meta">
						<b>{message.sender_name}</b>{#if message.to.length}<span class="private">Private</span>{/if}
					</p>
					<p class="text">{message.text}</p>
				</li>
			{/each}
		</ol>
	{:else}
		<p class="empty" aria-live="polite">No messages yet. Say hello to the table.</p>
	{/if}
	<form onsubmit={submit}>
		<label for="chat-message" class="sr-only">Message</label>
		<textarea
			id="chat-message"
			bind:value={text}
			maxlength="1000"
			required
			placeholder="Message"
			onkeydown={(e) => {
				if (e.key === 'Enter' && !e.shiftKey) {
					e.preventDefault();
					e.currentTarget.form?.requestSubmit();
				}
			}}></textarea>
		{#if recipients.length}
			<fieldset>
				<legend>Private to</legend>
				{#each recipients as member (member.account_id)}
					<label class="check"
						><input type="checkbox" value={member.account_id} bind:group={to} />
						{member.display_name} <small>({member.role})</small></label
					>
				{/each}
			</fieldset>
		{/if}
		<Button type="submit" size="sm" disabled={to.length ? !canPrivate : !canGroup}
			>Send {to.length ? 'private' : 'to group'}</Button
		>
	</form>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.chat {
		display: grid;
		gap: var(--space-2);
	}
	p {
		margin: 0;
	}
	ol {
		display: grid;
		gap: var(--space-2);
		max-height: 18rem;
		margin: 0;
		padding: 0;
		overflow: auto;
		list-style: none;
		overscroll-behavior: contain;
	}
	li {
		display: grid;
		gap: 0.1rem;
		padding: var(--space-1) var(--space-2);
		border-radius: var(--radius-md);
		background: var(--table-control);
		overflow-wrap: anywhere;
	}
	li.own {
		background: var(--table-control-active);
	}
	.meta {
		display: flex;
		align-items: baseline;
		gap: var(--space-2);
		font-size: var(--text-xs);
	}
	.private {
		color: var(--table-accent);
	}
	.empty {
		padding: var(--space-3) 0;
		color: var(--ink-muted);
		text-align: center;
	}
	form {
		gap: var(--space-2);
	}
	textarea {
		display: block;
		width: 100%;
		min-height: 4rem;
		resize: vertical;
		font-size: var(--text-sm);
	}
	fieldset {
		display: grid;
		gap: var(--space-1);
		max-height: 8rem;
		margin: 0;
		padding: var(--space-1) var(--space-2) var(--space-2);
		overflow: auto;
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
	}
	legend {
		padding: 0 var(--space-1);
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		font-weight: 400;
	}
	form :global(.button) {
		justify-self: end;
	}
	.error {
		color: var(--danger);
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		margin: -1px;
		overflow: hidden;
		clip: rect(0, 0, 0, 0);
		white-space: nowrap;
	}
</style>
