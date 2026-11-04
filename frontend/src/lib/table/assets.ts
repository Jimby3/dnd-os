import type { AssetPlacement } from './state';

export type LibraryAsset = { id:string; name:string; kind:'map'|'token'|'effect'|'prop'; visibility:string; image_url:string; favorite:boolean; can_delete:boolean };

export function filterAssets(assets:LibraryAsset[],name:string,kind:string,favoritesOnly=false){
	const query=name.trim().toLocaleLowerCase();
	return assets.filter((asset)=>asset.name.toLocaleLowerCase().includes(query)&&(!kind||asset.kind===kind)&&(!favoritesOnly||asset.favorite));
}

export function placementForAsset(asset:LibraryAsset,id:string,x:number,y:number):AssetPlacement {
	if(asset.kind==='map')throw new Error('Maps are not placed as objects');
	return {id,asset_id:asset.id,kind:asset.kind,image:asset.image_url,x,y,width:1,height:1};
}
