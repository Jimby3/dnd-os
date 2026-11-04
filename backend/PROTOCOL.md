# WebSocket room protocol

## Asset API

All asset endpoints require a session bearer token. Campaign asset search requires campaign membership.

`GET /api/campaigns/{id}/assets?name=<text>&kind=<kind>` searches shared and built-in assets. It also returns the current user's private uploads. Kinds are `map`, `token`, `effect`, and `prop`.

`POST /api/campaigns/{id}/assets` accepts multipart fields `file`, `name`, `kind`, and optional `visibility`. Uploads accept PNG, JPEG, and WebP files up to 10 MiB. Visibility is `shared` by default or `private` for an owner-only upload.

`GET /api/assets/{asset}/image?campaign={id}` returns an image to a campaign member. The owner can fetch a private image. Campaign members can fetch a private image after its owner places it in the room.

`PUT` and `DELETE /api/assets/{asset}/favorite` add or remove a shared asset favorite. `DELETE /api/assets/{asset}?campaign={id}` removes an asset from search. The uploader or a campaign DM can remove a shared asset. The owner can remove a private asset. Existing room placements keep access to removed images.

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a snapshot after connection and after each `sync` request. Each snapshot contains `state`, `rolls`, and, for players, `perms`.
Room state also contains placed library assets in `assets`, keyed by placement ID.
The `rolls` field contains the latest 50 campaign rolls, oldest first. Players receive only their own effective `perms` map.
DM snapshots omit `perms`. Player snapshots omit hidden tokens and combat entries.
A hidden active turn uses `active:"",masked:true`.

Clients send JSON objects with `type` and `payload` fields:

| Type | Payload | Permission |
| --- | --- | --- |
| `token.add` | `{id,name,x,y,hidden,image}` | DM |
| `token.move` | `{id,x,y}` | DM or player with `token.move`, visible token only |
| `token.update` | `{id,name,hidden,image}` | DM |
| `token.remove` | `{id}` | DM |
| `fog.add` | `{id,mode,shape,points}` | DM |
| `fog.clear` | `{}` | DM |
| `fog.remove` | `{id}` | DM |
| `map.set` | `{url,width,height,grid}` | DM |
| `asset.add` | `{id,asset_id,kind,image,x,y,width,height}` | DM; the server checks campaign access and resolves the image URL |
| `asset.update` | `{id,x?,y?,width?,height?}` | DM |
| `asset.remove` | `{id}` | DM |
| `dice.roll` | `{expression}` | DM or player with `dice.roll` |
| `combat.add` | `{id,name,init,tokenId?,hidden?}` | DM or player with `combat` for own entry |
| `combat.update` | `{id,name?,init?,tokenId?,hidden?}` | DM any; player with `combat` on own entry |
| `combat.remove` | `{id}` | DM any; player with `combat` on own entry |
| `combat.move` | `{id,dir}` (`-1` or `1`) | DM, across tied initiative only |
| `combat.conditions` | `{id,conditions:[{label,rounds}]}` | DM any; player with `combat` on own entry |
| `combat.turn` | `{action}` (`start`, `next`, `prev`, `end`) | DM; player with `combat` may use `next` on own active turn |
| `combat.clear` | `{}` | DM |
| `sync` | `{}` | DM or player |

Accepted changes are broadcast as `{type:"event",rev,change:{type,payload}}`. Combat changes use `combat.set` with a complete role-specific view. `next` ticks counted conditions on the ending entry; `prev` does not restore them. Invalid or forbidden changes return `{type:"error",error}`. A denied capability returns `{type:"error",error:"permission denied: <capability>"}`. A token hidden by the DM produces `token.remove` for players; unhidden tokens produce `token.add`. Coordinates and shapes are stored as supplied. The server does not calculate vision or fog geometry.

## Player permissions

The capability keys are `token.move`, `dice.roll`, and `combat`. Missing campaign defaults allow a capability.
Player overrides take precedence over campaign defaults. DMs bypass these checks.
With `combat` allowed, players may change their own entries and conditions. They may use `combat.turn` `next` on their own active turn.
Players cannot use `combat.move`, `combat.clear`, or `combat.turn` `start`, `prev`, or `end`.

DM members can read or replace all permissions with `GET` and `PUT /api/campaigns/{id}/permissions`.
PUT accepts `{defaults:{capability:boolean},overrides:{accountId:{capability:boolean}}}`.
It returns 400 for unknown capabilities or overrides for non-player accounts. It returns 403 for non-DMs.
After a change, the server sends each player `{type:"perms",perms:{...}}`.

Dice notation accepts `dS` or `NdS` with one optional signed modifier. It allows 1 to 20 dice, 2 to 100 sides, and modifiers from -100 to 100. The server normalizes omitted counts to `1dS`, rolls with `crypto/rand`, saves the result, then broadcasts `{type:"dice.roll",roll:{id,roller_account_id,roller_name,expression,dice,modifier,total,created_at}}`. Dice broadcasts do not include or change a map revision. A failed save sends an error to the roller and sends no roll to the room.
