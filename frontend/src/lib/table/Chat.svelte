<script lang="ts">
	import { tick } from 'svelte';
	import { Check, ChevronDown, Lock, Reply } from '@lucide/svelte';
	import Button from '#lib/ui/Button.svelte';
	import { parseWhisper, recipientLabel, replyTargets, type Member } from './chat';
	import type { ChatMessage } from './state';
	import { toast } from './toast.svelte';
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
	let open = $state(false);
	let chip: HTMLButtonElement;
	let menu = $state<HTMLElement>();
	let field: HTMLTextAreaElement;
	let list = $state<HTMLElement>();
	let others = $derived(members.filter((member) => member.account_id !== accountId));
	let dms = $derived(others.filter((member) => member.role === 'dm'));
	let label = $derived(recipientLabel(to, members));
	let blocked = $derived(to.length ? !canPrivate : !canGroup);
	// Keep the newest message in view. Loading older messages does not change the last id.
	$effect(() => {
		if (messages.at(-1)?.id !== undefined) list?.scrollTo({ top: list.scrollHeight });
	});
	const nameOf = (id: string) =>
		id === accountId ? 'you' : (members.find((m) => m.account_id === id)?.display_name ?? 'Unknown');
	const items = () => [...(menu?.querySelectorAll<HTMLElement>('[role^="menuitem"]') ?? [])];
	const toggle = async () => {
		open = !open;
		if (!open) return;
		await tick();
		(items().find((item) => item.getAttribute('aria-checked') === 'true') ?? items()[0])?.focus();
	};
	const closeMenu = () => {
		open = false;
		chip.focus();
	};
	const pick = (id: string) => (to = to.includes(id) ? to.filter((x) => x !== id) : [...to, id]);
	const menuKeys = (event: KeyboardEvent) => {
		if (event.key === 'Escape') {
			event.stopPropagation();
			return closeMenu();
		}
		const list = items();
		const at = list.indexOf(document.activeElement as HTMLElement);
		const step = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: list.length - 1 }[event.key];
		// Type-ahead: a letter moves to the next item that starts with it.
		const typed =
			event.key.length === 1 && !event.ctrlKey && !event.metaKey
				? [...list.slice(at + 1), ...list.slice(0, at + 1)].find((item) =>
						item.textContent?.trim().toLowerCase().startsWith(event.key.toLowerCase())
					)
				: undefined;
		if (step === undefined && !typed) return;
		event.preventDefault();
		(typed ?? list[(step! + list.length) % list.length]).focus();
	};
	const leave = (event: FocusEvent) => {
		const next = event.relatedTarget as Node | null;
		if (next && !menu?.contains(next) && next !== chip) open = false;
	};
	const reply = (message: ChatMessage) => {
		to = replyTargets(message, accountId);
		open = false;
		field.focus();
	};
	const loadOlder = () => {
		if (messages.length) send('chat.history', { before: messages[0].id });
	};
	const submit = (event: SubmitEvent) => {
		event.preventDefault();
		const whisper = parseWhisper(text, members, accountId);
		if (whisper && 'error' in whisper) return toast(whisper.error, 'error');
		if (whisper && !canPrivate) return toast('You cannot send private messages here.', 'error');
		if (!text.trim() || (!whisper && blocked)) return;
		send('chat.send', whisper ?? { text, to });
		text = '';
	};
</script>

<section class={['chat', { picking: open }]} aria-label="Campaign chat">
	<h2>Chat</h2>
	{#if more}<Button variant="ghost" size="sm" onclick={loadOlder}>Load older</Button>{/if}
	{#if messages.length}
		<ol bind:this={list} aria-live="polite">
			{#each messages as message (message.id)}
				{@const own = message.sender_account_id === accountId}
				<li class={{ own, private: message.to.length > 0 }}>
					<p class="meta">
						<b>{own ? 'You' : message.sender_name}</b>
						{#if message.to.length}
							<Lock size={12} aria-hidden="true" />
							<span class="sr-only">Private message</span>
							<span class="to">to {message.to.map(nameOf).join(', ')}</span>
						{/if}
						{#if message.to.length && !own && canPrivate}
							<button
								type="button"
								class="reply"
								aria-label="Reply privately to {message.sender_name}"
								onclick={() => reply(message)}><Reply size={14} aria-hidden="true" /> Reply</button
							>
						{/if}
					</p>
					<p class="text">{message.text}</p>
				</li>
			{/each}
		</ol>
	{:else}
		<p class="empty" aria-live="polite">No messages yet. Say hello to the table.</p>
	{/if}
	<form onsubmit={submit}>
		{#if open}
			<div
				bind:this={menu}
				id="chat-recipients"
				class="menu"
				role="menu"
				tabindex="-1"
				aria-label="Send to"
				onkeydown={menuKeys}
				onfocusout={leave}
			>
				<button
					type="button"
					role="menuitemradio"
					aria-checked={to.length === 0}
					onclick={() => ((to = []), closeMenu())}
				>
					<span class="tick"
						>{#if !to.length}<Check size={14} aria-hidden="true" />{/if}</span
					>Everyone
				</button>
				{#if canPrivate}
					{#if dms.length}
						<button
							type="button"
							role="menuitem"
							onclick={() => ((to = dms.map((m) => m.account_id)), closeMenu())}
						>
							<span class="tick"></span>DM only
						</button>
					{/if}
					{#each others as member (member.account_id)}
						<button
							type="button"
							role="menuitemcheckbox"
							aria-checked={to.includes(member.account_id)}
							onclick={() => pick(member.account_id)}
						>
							<span class="tick"
								>{#if to.includes(member.account_id)}<Check size={14} aria-hidden="true" />{/if}</span
							>{member.display_name}
							<small>({member.role})</small>
						</button>
					{/each}
				{/if}
			</div>
		{/if}
		<label for="chat-message" class="sr-only">Message</label>
		<textarea
			id="chat-message"
			bind:this={field}
			bind:value={text}
			class={{ private: to.length > 0 }}
			maxlength="1000"
			required
			placeholder={to.length
				? `Private to ${label}`
				: canGroup
					? 'Message everyone, or /w name message'
					: 'You cannot message everyone'}
			onkeydown={(e) => {
				if (e.key === 'Enter' && !e.shiftKey) {
					e.preventDefault();
					e.currentTarget.form?.requestSubmit();
				}
			}}></textarea>
		<div class="actions">
			<button
				bind:this={chip}
				type="button"
				class={['chip', { private: to.length > 0 }]}
				aria-haspopup="menu"
				aria-expanded={open}
				aria-controls="chat-recipients"
				aria-label="Send to: {label}"
				onclick={toggle}
			>
				{#if to.length}<Lock size={14} aria-hidden="true" />{/if}
				<span class="chip-text">To {label}</span>
				<ChevronDown size={14} aria-hidden="true" />
			</button>
			<Button type="submit" size="sm" disabled={blocked && !text.startsWith('/w')}>Send</Button>
		</div>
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
		max-height: min(18rem, 26dvh);
		margin: 0;
		padding: 0;
		overflow: auto;
		list-style: none;
		overscroll-behavior: contain;
	}
	.picking ol {
		max-height: 5rem;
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
	li.private {
		border-inline-start: 3px solid var(--table-accent);
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: var(--space-1);
		font-size: var(--text-xs);
	}
	.to {
		color: var(--table-accent-bright);
	}
	.meta :global(svg) {
		color: var(--table-accent-bright);
	}
	.reply {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-height: var(--table-control-compact);
		margin-inline-start: auto;
		padding: 0 var(--space-2);
		border-radius: var(--radius-md);
		color: var(--ink-muted);
		font-size: var(--text-xs);
	}
	.reply:hover {
		background: var(--table-hover);
		color: var(--ink);
	}
	.empty {
		padding: var(--space-3) 0;
		color: var(--ink-muted);
		text-align: center;
	}
	form {
		display: grid;
		gap: var(--space-2);
	}
	textarea {
		display: block;
		width: 100%;
		min-height: 4rem;
		resize: vertical;
		font-size: var(--text-sm);
	}
	textarea.private {
		border-color: var(--table-accent);
	}
	.actions {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-2);
	}
	.chip {
		display: inline-flex;
		align-items: center;
		gap: var(--space-1);
		min-width: 0;
		min-height: var(--table-control-size);
		padding: 0 var(--space-2);
		border-radius: var(--radius-md);
		background: var(--table-control);
		font-size: var(--text-sm);
	}
	.chip:hover {
		background: var(--table-control-active);
	}
	.chip.private {
		color: var(--table-accent-bright);
	}
	.chip-text {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.menu {
		display: grid;
		max-height: 9rem;
		padding: var(--space-1);
		overflow: auto;
		border: 1px solid var(--line);
		border-radius: var(--radius-md);
		background: var(--table-control);
		overscroll-behavior: contain;
	}
	.menu button {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		min-height: var(--table-control-compact);
		padding: 0 var(--space-2);
		border-radius: var(--radius-sm);
		text-align: start;
		font-size: var(--text-sm);
	}
	.menu button:hover {
		background: var(--table-hover);
	}
	.menu small {
		color: var(--ink-muted);
	}
	.tick {
		display: inline-flex;
		width: 1rem;
		color: var(--table-accent-bright);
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
