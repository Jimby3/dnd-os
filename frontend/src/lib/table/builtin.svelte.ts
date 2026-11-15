import type { LibraryAsset } from './assets';
import { toast } from './toast.svelte';

/** The builtin tokens, loaded once per page. The Map panel loads its own library. */
export const builtin = $state<{ tokens: LibraryAsset[] }>({ tokens: [] });
let loading: Promise<void> | null = null;

export function loadBuiltin(campaign: string) {
	loading ??= (async () => {
		try {
			const r = await fetch(`/api/campaigns/${campaign}/assets?kind=token`);
			if (!r.ok) throw new Error('assets');
			const list: LibraryAsset[] = (await r.json()).assets ?? [];
			builtin.tokens = list.filter((a) => a.visibility === 'builtin');
		} catch {
			loading = null;
			toast('Sample art could not load', 'error');
		}
	})();
	return loading;
}
