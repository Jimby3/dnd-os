import type { LibraryAsset } from './assets';
import { toast } from './toast.svelte';

/** The builtin and uploaded tokens, loaded once per page. An upload reloads them. The Map panel loads its own library. */
export const builtin = $state<{ tokens: LibraryAsset[] }>({ tokens: [] });
let loading: Promise<void> | null = null;

export function loadBuiltin(campaign: string, reload = false) {
	if (reload) loading = null;
	loading ??= (async () => {
		try {
			const r = await fetch(`/api/campaigns/${campaign}/assets?kind=token`);
			if (!r.ok) throw new Error('assets');
			builtin.tokens = (await r.json()).assets ?? [];
		} catch {
			loading = null;
			toast('Sample art could not load', 'error');
		}
	})();
	return loading;
}
