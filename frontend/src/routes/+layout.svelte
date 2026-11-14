<script lang="ts">
	import Button from '#lib/ui/Button.svelte';
	import { onMount } from 'svelte';
	import '../app.css';
	import { tick } from 'svelte';
	import { page } from '$app/state';
	import PageShell from '#lib/ui/PageShell.svelte';
	import favicon from '#lib/assets/favicon.svg';
	import type { LayoutProps } from './$types';

	let { children }: LayoutProps = $props();
	let dialog: HTMLDialogElement;
	let feedbackInput: HTMLTextAreaElement;
	let feedback = $state('');
	let status = $state('');
	let pending = $state(false);
	let isDark = $state(false);

	onMount(() => {
		const onTableFeedback = () => void openFeedback();
		window.addEventListener('table-feedback', onTableFeedback);
		const saved = localStorage.getItem('dnd-os-theme');
		isDark = saved ? saved === 'dark' : window.matchMedia('(prefers-color-scheme: dark)').matches;
		document.documentElement.dataset.theme = isDark ? 'dark' : 'light';
		return () => window.removeEventListener('table-feedback', onTableFeedback);
	});

	function toggleTheme() {
		isDark = !isDark;
		document.documentElement.dataset.theme = isDark ? 'dark' : 'light';
		localStorage.setItem('dnd-os-theme', isDark ? 'dark' : 'light');
	}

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
</script>

<svelte:head>
	<link rel="icon" href={favicon} />
</svelte:head>

{#snippet controls()}
	<Button variant="secondary" onclick={toggleTheme}>{isDark ? 'Light mode' : 'Dark mode'}</Button>
	{#if user}<Button variant="secondary" onclick={openFeedback}>Feedback</Button>{/if}
{/snippet}

{#if user && !plain}
	<PageShell {user} breadcrumb={campaign?.name} {controls}>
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
			<button type="button" class="close-button" aria-label="Close feedback" onclick={() => dialog.close()}
				>×</button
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
		width: min(26rem, calc(100vw - 2rem));
		border: 1px solid var(--line-strong);
		border-radius: 0.75rem;
		padding: 1rem;
		color: var(--ink);
		background: var(--paper-raised);
		box-shadow: var(--shadow-modal);
	}
	.feedback-dialog::backdrop {
		background: var(--scrim);
	}
	form {
		display: grid;
		gap: 0.75rem;
	}
	.dialog-heading {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	h2 {
		margin: 0;
		font-size: 1.2rem;
	}
	.close-button {
		min-width: 2.75rem;
		min-height: 2.75rem;
		border-radius: var(--radius-sm);
		color: var(--ink-muted);
		font-size: 1.5rem;
		cursor: pointer;
	}
	.close-button:hover {
		background: var(--paper-deep);
		color: var(--ink);
	}
	textarea {
		box-sizing: border-box;
		width: 100%;
		resize: vertical;
		border: 1px solid var(--line-strong);
		border-radius: 0.5rem;
		padding: 0.7rem;
		background: var(--paper);
		color: var(--ink);
		font: inherit;
	}
	textarea:focus-visible {
		outline: 2px solid transparent;
		box-shadow: var(--focus);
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
