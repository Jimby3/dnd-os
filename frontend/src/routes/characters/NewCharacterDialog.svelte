<script lang="ts">
	import Dialog from '#lib/ui/Dialog.svelte';
	import NewCharacterForm from './NewCharacterForm.svelte';

	let {
		open = $bindable(false),
		...rest
	}: {
		open?: boolean;
		campaigns: { campaign: { id: string; name: string } }[];
		players: Record<string, { account_id: string; display_name: string }[]>;
		campaignID: string | null;
	} = $props();
</script>

<Dialog bind:open title="New character">
	<NewCharacterForm close={() => (open = false)} {...rest} />
</Dialog>
