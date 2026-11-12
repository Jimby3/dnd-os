export type LibraryAsset = {
	id: string;
	name: string;
	kind: 'map' | 'token' | 'effect' | 'prop';
	visibility: string;
	image_url: string;
	favorite: boolean;
	can_delete: boolean;
};

export function filterAssets(assets: LibraryAsset[], name: string, kind: string, favoritesOnly = false) {
	const query = name.trim().toLocaleLowerCase();
	return assets.filter(
		(asset) =>
			asset.name.toLocaleLowerCase().includes(query) &&
			(!kind || asset.kind === kind) &&
			(!favoritesOnly || asset.favorite)
	);
}
