<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { onMount } from 'svelte';
	import '../app.css';
	import { tick } from 'svelte';
	import { page } from '$app/state';
	import PageShell from '#lib/ui/PageShell.svelte';
	import { X } from '@lucide/svelte';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let dialog: HTMLDialogElement;
	let feedbackInput: HTMLTextAreaElement;
	let feedback = $state('');
	let status = $state('');
	let pending = $state(false);

	onMount(() => {
		const onTableFeedback = () => void openFeedback();
		window.addEventListener('table-feedback', onTableFeedback);
		return () => window.removeEventListener('table-feedback', onTableFeedback);
	});

	async function openFeedback() {
		opener = document.activeElement as HTMLElement | null;
		status = '';
		dialog.showModal();
		await tick();
		feedbackInput.focus();
	}

	let opener: HTMLElement | null = null;

	function restoreFocus() {
		opener?.focus();
	}

	async function submitFeedback(event: SubmitEvent) {
		event.preventDefault();
		pending = true;
		status = '';
		try {
			const response = await fetch('/api/feedback', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ feedback, pagePath: window.location.pathname })
			});
			const result = await response.json();
			if (!response.ok) throw new Error(result.error ?? 'Feedback could not be sent.');
			feedback = '';
			status = 'Feedback sent. Thank you.';
		} catch (error) {
			status = error instanceof Error ? error.message : 'Feedback could not be sent.';
		} finally {
			pending = false;
		}
	}
	let user = $derived(page.data.user);
	let campaign = $derived(page.data.campaign);
	let path = $derived(page.url.pathname);
	let plain = $derived(path === '/login' || path.startsWith('/invite/') || path.endsWith('/table'));
	let breadcrumb = $derived.by(() => {
		if (campaign?.name) return [{ label: campaign.name }];
		if (path === '/characters') return [{ label: 'Character sheets' }];
		const sheet = page.data.sheet?.data?.name;
		if (path.startsWith('/characters/'))
			return [{ href: '/characters', label: 'Character sheets' }, ...(sheet ? [{ label: sheet }] : [])];
		return [];
	});
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#snippet controls()}
	{#if user}<Button variant="ghost" onclick={openFeedback}>Send feedback</Button>{/if}
{/snippet}

{#if user && !plain}
	<PageShell {user} {breadcrumb} {controls}>
		{@render children()}
	</PageShell>
{:else}
	{#if !path.endsWith('/table')}<div class="utility">{@render controls()}</div>{/if}
	{@render children()}
{/if}

<dialog class="feedback-dialog" bind:this={dialog} aria-labelledby="feedback-title" onclose={restoreFocus}>
	<form onsubmit={submitFeedback}>
		<div class="dialog-heading">
			<h2 id="feedback-title">Send feedback</h2>
			<Button variant="icon" aria-label="Close feedback" onclick={() => dialog.close()}
				><X size={18} aria-hidden="true" /></Button
			>
		</div>
		<label for="feedback-text">What should we know?</label>
		<textarea
			id="feedback-text"
			bind:this={feedbackInput}
			bind:value={feedback}
			maxlength="2000"
			required
			rows="5"></textarea>
		{#if status}<p
				class:error={!status.startsWith('Feedback sent')}
				role={status.startsWith('Feedback sent') ? 'status' : 'alert'}
			>
				{status}
			</p>{/if}
		<div class="submit-row">
			<Button type="submit" disabled={pending}>{pending ? 'Sending…' : 'Send feedback'}</Button>
		</div>
	</form>
</dialog>

<style>
	.utility {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-end;
		gap: var(--space-2);
		padding: var(--space-3) var(--gutter) 0;
	}
	.feedback-dialog {
		width: min(var(--panel-width), 100vw - 2 * var(--space-3));
		border: 1px solid var(--line);
		border-radius: var(--radius-lg);
		padding: var(--space-4);
		color: var(--ink);
		background: var(--surface);
		box-shadow: var(--shadow-modal);
	}
	.feedback-dialog::backdrop {
		background: var(--scrim);
	}
	.dialog-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin-top: calc(-1 * var(--space-2));
		margin-right: calc(-1 * var(--space-2));
	}
	h2 {
		margin: 0;
		font-size: var(--text-lg);
	}
	.submit-row {
		justify-self: end;
	}
	p {
		margin: 0;
	}
	.error {
		color: var(--danger);
	}
</style>
