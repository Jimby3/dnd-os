export type LibraryAsset = {
	id: string;
	name: string;
	kind: 'map' | 'token' | 'effect' | 'prop';
	visibility: string;
	image_url: string;
	favorite: boolean;
	can_delete: boolean;
	can_rename: boolean;
	thumb_url: string;
	grid_size: number | null;
	grid_offset_x: number;
	grid_offset_y: number;
	category: string | null;
	/** Walls the map loads with, from its Universal VTT file. */
	walls: number;
};

/** Splits tokens into the Heroes, Monsters, and Uploads groups. Other builtin tokens are not presets. */
export function groupTokens(tokens: LibraryAsset[]) {
	return [
		{ label: 'Heroes', items: tokens.filter((t) => t.category === 'hero') },
		{ label: 'Monsters', items: tokens.filter((t) => t.category === 'monster') },
		{ label: 'Uploads', items: tokens.filter((t) => t.visibility !== 'builtin') }
	].filter((group) => group.items.length);
}

export function filterAssets(assets: LibraryAsset[], name: string, kind: string, favoritesOnly = false) {
	const query = name.trim().toLocaleLowerCase();
	return assets.filter(
		(asset) =>
			asset.name.toLocaleLowerCase().includes(query) &&
			(!kind || asset.kind === kind) &&
			(!favoritesOnly || asset.favorite)
	);
}

/** Favorites first, then by name. The same order as the server. */
export function sortAssets(assets: LibraryAsset[]) {
	return assets.toSorted(
		(a, b) =>
			Number(b.favorite) - Number(a.favorite) ||
			a.name.localeCompare(b.name, undefined, { sensitivity: 'base' })
	);
}
