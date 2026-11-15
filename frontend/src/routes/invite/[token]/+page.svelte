<script lang="ts">
	import { page } from '$app/state';
	import { enhance } from '$app/forms';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Panel from '#lib/ui/Panel.svelte';
	import type { PageProps } from './$types';
	let { data, form }: PageProps = $props();
	let pending = $state(false);
	let showPassword = $state(false);
	let loginMode = $derived(page.url.searchParams.get('mode') === 'login');
	const focusError = () =>
		requestAnimationFrame(() => document.querySelector<HTMLElement>('[aria-invalid="true"]')?.focus());
</script>

<svelte:head
	><title>{data.invite ? `Join ${data.invite.campaign_name} · dnd-os` : 'Invite unavailable · dnd-os'}</title
	></svelte:head
>
<Panel>
	{#if data.error}
		<h1>Invite unavailable</h1>
		<Alert>{data.error}</Alert>
		<p class="back"><a href="/login">Return to log in</a></p>
	{:else}
		<h1>{data.user ? `Join ${data.invite.campaign_name}` : data.invite.campaign_name}</h1>
		<p class="role-line">
			You are invited as {data.invite.role === 'dm' ? 'a Dungeon Master' : 'a player'}.
		</p>
		{#if form?.error}<div class="form-alert"><Alert>{form.error}</Alert></div>{/if}
		{#if data.user}
			<p>Continue as <strong>{data.user.display_name}</strong> ({data.user.email}).</p>
			<form
				method="POST"
				action="?/join"
				use:enhance={() => {
					pending = true;
					return async ({ update }) => {
						pending = false;
						await update();
						focusError();
					};
				}}
			>
				<input type="hidden" name="email" value={data.user.email} />
				<Field label="Password" forId="join-password" error={form?.passwordError}
					><div class="password">
						<input
							id="join-password"
							type={showPassword ? 'text' : 'password'}
							name="password"
							autocomplete="current-password"
							required
							aria-invalid={form?.passwordError ? 'true' : undefined}
							aria-describedby={form?.passwordError ? 'join-password-error' : undefined}
						/><span class="reveal"
							><Button
								variant="secondary"
								size="sm"
								type="button"
								onclick={() => (showPassword = !showPassword)}
								aria-label={showPassword ? 'Hide password' : 'Show password'}
								>{showPassword ? 'Hide' : 'Show'}</Button
							></span
						>
					</div></Field
				>
				<Button type="submit" disabled={pending}>{pending ? 'Joining…' : 'Join campaign'}</Button>
			</form>
			<form class="logout" method="POST" action="/logout">
				<button type="submit" class="text-button">Not you? Log out</button>
			</form>
		{:else if loginMode}
			<h2>Log in and join</h2>
			<form
				method="POST"
				action="?/join"
				use:enhance={() => {
					pending = true;
					return async ({ update }) => {
						pending = false;
						await update();
						focusError();
					};
				}}
			>
				<Field label="Email" forId="join-email" error={form?.emailError}
					><input
						id="join-email"
						type="email"
						name="email"
						autocomplete="username"
						required
						value={form?.email ?? ''}
						aria-invalid={form?.emailError ? 'true' : undefined}
						aria-describedby={form?.emailError ? 'join-email-error' : undefined}
					/></Field
				>
				<Field label="Password" forId="join-password" error={form?.passwordError}
					><div class="password">
						<input
							id="join-password"
							type={showPassword ? 'text' : 'password'}
							name="password"
							autocomplete="current-password"
							required
							aria-invalid={form?.passwordError ? 'true' : undefined}
							aria-describedby={form?.passwordError ? 'join-password-error' : undefined}
						/><span class="reveal"
							><Button
								variant="secondary"
								size="sm"
								type="button"
								onclick={() => (showPassword = !showPassword)}
								aria-label={showPassword ? 'Hide password' : 'Show password'}
								>{showPassword ? 'Hide' : 'Show'}</Button
							></span
						>
					</div></Field
				>
				<Button type="submit" disabled={pending}>{pending ? 'Joining…' : 'Log in and join'}</Button>
			</form>
			<p class="switch">New to dnd-os? <a href="?mode=create">Create an account</a></p>
		{:else}
			<h2>Create an account</h2>
			<form
				method="POST"
				action="?/register"
				use:enhance={() => {
					pending = true;
					return async ({ update }) => {
						pending = false;
						await update();
						focusError();
					};
				}}
			>
				<Field label="Email" forId="register-email" error={form?.emailError}
					><input
						id="register-email"
						type="email"
						name="email"
						autocomplete="username"
						required
						value={form?.email ?? ''}
						aria-invalid={form?.emailError ? 'true' : undefined}
						aria-describedby={form?.emailError ? 'register-email-error' : undefined}
					/></Field
				>
				<Field label="Display name" forId="register-name" error={form?.nameError}
					><input
						id="register-name"
						name="name"
						autocomplete="name"
						required
						value={form?.name ?? ''}
						aria-invalid={form?.nameError ? 'true' : undefined}
						aria-describedby={form?.nameError ? 'register-name-error' : undefined}
					/></Field
				>
				<Field
					label="Password"
					forId="register-password"
					hint="Use 8 to 72 characters."
					error={form?.passwordError}
					><div class="password">
						<input
							id="register-password"
							type={showPassword ? 'text' : 'password'}
							name="password"
							autocomplete="new-password"
							minlength="8"
							maxlength="72"
							required
							aria-invalid={form?.passwordError ? 'true' : undefined}
							aria-describedby={form?.passwordError ? 'register-password-error' : undefined}
						/><span class="reveal"
							><Button
								variant="secondary"
								size="sm"
								type="button"
								onclick={() => (showPassword = !showPassword)}
								aria-label={showPassword ? 'Hide password' : 'Show password'}
								>{showPassword ? 'Hide' : 'Show'}</Button
							></span
						>
					</div></Field
				>
				<Button type="submit" disabled={pending}
					>{pending ? 'Creating account…' : 'Create account and join'}</Button
				>
			</form>
			<p class="switch">Already have an account? <a href="?mode=login">Log in and join</a></p>
		{/if}
	{/if}
</Panel>

<style>
	.role-line {
		color: var(--ink-muted);
		margin-top: calc(-1 * var(--space-2));
		margin-bottom: var(--space-4);
	}
	h2 {
		margin: var(--space-4) 0 var(--space-3);
		font-size: var(--text-lg);
	}
	.form-alert {
		margin-bottom: var(--space-3);
	}
	.password {
		display: grid;
	}
	.password > * {
		grid-area: 1 / 1;
	}
	.password input {
		padding-inline-end: calc(4 * var(--space-3) + var(--space-2));
	}
	.reveal {
		justify-self: end;
		align-self: center;
		margin-inline-end: var(--space-1);
	}
	.switch,
	.back {
		margin: var(--space-4) 0 0;
		color: var(--ink-muted);
		font-size: var(--text-sm);
	}
	.logout {
		margin-top: var(--space-3);
	}
	.text-button {
		color: var(--ink-muted);
		font-size: var(--text-sm);
		text-decoration: underline;
		text-decoration-color: var(--line-strong);
		text-underline-offset: 0.2em;
	}
	@media (hover: hover) {
		.text-button:hover {
			color: var(--ink);
			text-decoration-color: var(--accent);
		}
	}
</style>
