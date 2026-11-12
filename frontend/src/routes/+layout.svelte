<script lang="ts">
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
		status = '';
		dialog.showModal();
		await tick();
		feedbackInput.focus();
	}

	function restoreFocus() {
		document.querySelector<HTMLButtonElement>('.feedback-button')?.focus();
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

{#if user && !plain}
	<PageShell {user} breadcrumb={campaign?.name}>
		{@render children()}
	</PageShell>
{:else}
	{@render children()}
{/if}

{#if !path.endsWith('/table')}
	<button
		class="theme-toggle"
		type="button"
		onclick={toggleTheme}
		aria-label={isDark ? 'Switch to light mode' : 'Switch to dark mode'}
	>
		{isDark ? 'Light mode' : 'Dark mode'}
	</button>
{/if}

{#if !path.endsWith('/table')}<button class="feedback-button" type="button" onclick={openFeedback}
		>Feedback</button
	>{/if}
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
		<button type="submit" disabled={pending}>{pending ? 'Sending…' : 'Send feedback'}</button>
	</form>
</dialog>

<style>
	.theme-toggle {
		position: fixed;
		z-index: 2000;
		left: calc(1rem + env(safe-area-inset-left));
		bottom: calc(1rem + env(safe-area-inset-bottom));
		border-color: var(--line-strong);
		border-radius: 999px;
		padding: 0.55rem 0.9rem;
		background: var(--paper-raised);
		color: var(--ink);
		box-shadow: var(--shadow);
	}
	.theme-toggle:hover {
		background: var(--paper-deep);
		color: var(--ink);
	}
	.feedback-button {
		position: fixed;
		z-index: 2000;
		right: calc(1rem + env(safe-area-inset-right));
		bottom: calc(1rem + env(safe-area-inset-bottom));
		border: 0;
		border-radius: 999px;
		padding: 0.7rem 1rem;
		color: white;
		background: #5b3b8a;
		box-shadow: 0 2px 12px #0005;
		font: inherit;
		font-weight: 700;
		cursor: pointer;
	}
	.feedback-dialog {
		width: min(26rem, calc(100vw - 2rem));
		border: 1px solid #3d4351;
		border-radius: 0.75rem;
		padding: 1rem;
		color: #f2f4f8;
		background: #171b24;
		box-shadow: 0 1.25rem 4rem #0009;
	}
	.feedback-dialog::backdrop {
		background: #05070bc9;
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
		border: 0;
		background: transparent;
		color: #c5cad4;
		font-size: 1.5rem;
		cursor: pointer;
	}
	.close-button:hover {
		background: #2a3040;
		color: white;
	}
	textarea {
		box-sizing: border-box;
		width: 100%;
		resize: vertical;
		border: 1px solid #454d5e;
		border-radius: 0.5rem;
		padding: 0.7rem;
		background: #222836;
		color: #f2f4f8;
		font: inherit;
	}
	textarea:focus-visible {
		outline: 2px solid #9b8cff;
		outline-offset: 2px;
	}
	.feedback-dialog form > button[type='submit'] {
		justify-self: end;
		border-color: #8171f2;
		background: #7263df;
		color: white;
	}
	.feedback-dialog form > button[type='submit']:hover {
		background: #8171f2;
	}
	p {
		margin: 0;
	}
	.error {
		color: #ff9d9d;
	}
</style>
