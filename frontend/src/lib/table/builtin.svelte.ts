import type { LibraryAsset } from './assets';
import { toast } from './toast.svelte';

/** The builtin maps and tokens, loaded once per page. */
export const builtin = $state<{ maps: LibraryAsset[]; tokens: LibraryAsset[] }>({ maps: [], tokens: [] });
let loading: Promise<void> | null = null;

export function loadBuiltin(campaign: string) {
	loading ??= (async () => {
		try {
			for (const kind of ['map', 'token'] as const) {
				const r = await fetch(`/api/campaigns/${campaign}/assets?kind=${kind}`);
				if (!r.ok) throw new Error('assets');
				const list: LibraryAsset[] = (await r.json()).assets ?? [];
				builtin[`${kind}s`] = list.filter((a) => a.visibility === 'builtin');
			}
		} catch {
			loading = null;
			toast('Sample art could not load', 'error');
		}
	})();
	return loading;
}
