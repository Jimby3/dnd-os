<script lang="ts">
	import { enhance } from '$app/forms';
	import Alert from '#lib/ui/Alert.svelte';
	import Button from '#lib/ui/Button.svelte';
	import Field from '#lib/ui/Field.svelte';
	import Panel from '#lib/ui/Panel.svelte';
	import type { PageProps } from './$types';
	let { form }: PageProps = $props();
	let pending = $state(false);
	let showPassword = $state(false);
	const focusError = () =>
		requestAnimationFrame(() =>
			document.querySelector<HTMLElement>('[aria-invalid="true"], .summary')?.focus()
		);
</script>

<svelte:head><title>Log in · dnd-os</title></svelte:head>
<Panel>
	<h1>Log in</h1>
	{#if form?.error}<div class="summary" tabindex="-1"><Alert>{form.error}</Alert></div>{/if}
	<form
		method="POST"
		use:enhance={() => {
			pending = true;
			return async ({ update }) => {
				pending = false;
				await update();
				focusError();
			};
		}}
	>
		<Field label="Email" forId="login-email" error={form?.emailError}>
			<input
				id="login-email"
				type="email"
				name="email"
				autocomplete="username"
				required
				value={form?.email ?? ''}
				aria-invalid={form?.emailError ? 'true' : undefined}
				aria-describedby={form?.emailError ? 'login-email-error' : undefined}
			/>
		</Field>
		<Field label="Password" forId="login-password" error={form?.passwordError}>
			<div class="password">
				<input
					id="login-password"
					type={showPassword ? 'text' : 'password'}
					name="password"
					autocomplete="current-password"
					required
					aria-invalid={form?.passwordError ? 'true' : undefined}
					aria-describedby={form?.passwordError ? 'login-password-error' : undefined}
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
			</div>
		</Field>
		<Button type="submit" disabled={pending}>{pending ? 'Logging in…' : 'Log in'}</Button>
	</form>
</Panel>

<style>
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
	.summary {
		margin-bottom: var(--space-3);
	}
</style>
