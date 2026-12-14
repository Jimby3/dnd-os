# WebSocket room protocol

## Campaigns

`POST /api/campaigns` accepts `{name}` from a logged-in account. The name is trimmed and must have 1 to 80 characters (400 otherwise). The account becomes owner and DM, and the server returns the campaign with 201. An account may own 10 campaigns. The 11th returns 409. No session returns 401.

## Members

`GET /api/campaigns/{id}` returns each member as `{account_id, display_name, role, last_seen_at, online}`. `last_seen_at` is the time the account last joined or left the table (`null` if never). `online` is true while the account has a socket in the room. Only the campaign owner gets `email`. Other members get no `email` key.

`PATCH /api/campaigns/{id}/members/{account}` accepts `{role}` (`dm` or `player`). Only the owner may call it (403). An unknown member returns 404 and an invalid role 400. A change that leaves no DM returns 409 "A campaign needs at least one DM." The owner may change their own role.

`DELETE /api/campaigns/{id}/members/{account}` removes a member and returns 204. Only the owner may call it (403). The owner cannot be removed (409), and neither can the last DM (409). One transaction deletes the membership and unassigns the member's character sheets from the campaign (`campaign_id` becomes null and `revision` increases). The sheets stay with their owner. Chat messages, dice rolls, and tokens stay. Invites stay.

After either call the server closes every socket of that account in the room with WebSocket close code 4001. The close reason is `removed` or `role`. After `role` the client reconnects and gets a snapshot with the new role. After `removed`, a reconnect gets 403. Login sessions stay, because the account may belong to other campaigns.

The server sets `campaign_memberships.last_seen_at` when a socket joins the room and when it leaves. It does not write on each message.

## Scenes

All scene endpoints require a session bearer token and campaign DM membership. Players cannot list or manage scenes.

`GET /api/campaigns/{id}/scenes` returns `{scenes:[{id,name,created_at,updated_at,map_url,active}],active_scene_id}`. `active_scene_id` is `null` when no scene is active.

`POST /api/campaigns/{id}/scenes` accepts `{name}`. It saves the live table into the active scene, then switches to a new blank scene. It returns the new scene with status 201.

`PATCH /api/campaigns/{id}/scenes/{scene}` accepts `{name}` to rename a scene. `DELETE` removes it. The active scene cannot be deleted (409).

`POST /api/campaigns/{id}/scenes/{scene}/switch` saves the live table into the active scene, loads the target, and makes it active. The switch is one room-loop request, so no move lands between save and load. The scene save, the active scene, and the live table commit in one database transaction. A scene holds the map, tokens, props, fog, walls, drawings, combat, and exploration. Dice history and permissions stay campaign-wide. The server sends role-filtered snapshots to connected clients.

After each successful create, rename, delete, or switch, the server sends `{type:"scenes.changed"}` to the campaign's connected clients. A DM client reloads its scene list.

Names must contain 1 to 100 characters after trimming. A duplicate name in one campaign returns 409. Invalid names return 400. Unknown scenes return 404. Non-DMs return 403.

Migration 011 renames `encounter_presets` to `scenes`. It adds `campaigns.active_scene_id`. Each campaign with saved room state gets a scene with the first unused name of "Current table", "Current table 2", and so on. That scene becomes active.

## Map grid offset

`map.set` and `map.settings` accept `gridOffsetX` and `gridOffsetY`. Each is finite and in `[0, grid)`. Missing values mean 0. Grid lines start at the offset. Snap and measurement use the offset. `map.settings` wraps the offsets when `grid` changes.

## Asset size limits

Assets of kind `map` may be up to 25 MiB. Other kinds are limited to 10 MiB.

## Asset API

All asset endpoints require a session bearer token. Campaign asset search requires campaign membership.

`GET /api/campaigns/{id}/assets?name=<text>&kind=<kind>` is for the DM only (a player gets 403). It returns built-in assets, the shared assets uploaded in this campaign, and the DM's own uploads from any campaign. Kinds are `map`, `token`, `effect`, and `prop`. Favorites come first, then names. The list holds at most 500 assets.

`GET /api/assets/{asset}/image?campaign={id}` serves a shared image to its owner or the DM of its upload campaign. A player can load an image placed on the current campaign's table. Campaign members can load built-in images. A shared asset can be placed only in its upload campaign, or by its owner.

`POST /api/campaigns/{id}/assets` is for the DM only. It accepts multipart fields `file`, `name`, `kind`, and optional `visibility`. Uploads accept PNG, JPEG, and WebP files up to 10 MiB. A `map` upload also accepts a Universal VTT file (`.dd2vtt`, `.uvtt`, up to 25 MiB). The server stores its image, sets `grid_size` to the file's pixels per grid, and stores its walls (2000 at most). The response and the asset list carry `walls`, the wall count. Visibility is `shared` by default or `private` for an owner-only upload.

`PUT` and `DELETE /api/assets/{asset}/favorite` add or remove a shared asset favorite. `DELETE /api/assets/{asset}?campaign={id}` removes an asset from search. The uploader or a campaign DM can remove a shared asset. The owner can remove a private asset. Existing room placements keep access to removed images. `PATCH /api/assets/{asset}` with `{"name": "..."}` renames an asset. Only its owner can rename it (403). The name is 1 to 120 characters (400).

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a snapshot after connection and after each `sync` request.
Each snapshot contains `state`, `rolls`, `more_rolls`, `messages`, and `more_messages`. Player snapshots also contain `perms`.
The `rolls` field contains the latest 50 campaign rolls, oldest first. Players do not receive hidden rolls. `more_rolls` is true when older rolls may exist.
Players receive only their own effective `perms` map. DM snapshots omit `perms`.
Player snapshots include visible tokens, current visibility cells, and persistent exploration cells.
They omit hidden tokens and combat entries. They omit other accounts’ exploration data.
Room state also contains placed library assets in `assets`, keyed by placement ID.
A hidden active turn uses `active:"",masked:true`.

Clients send JSON objects with `type` and `payload` fields:

| Type | Payload | Permission |
| --- | --- | --- |
| `token.add` | `{id,name,x,y,size?,free?,hidden,image,asset_id?,ownerAccountId,currentHp,maxHp,lightRadius,visionRadius,auras}` | DM; with `asset_id`, the server checks the asset and sets `image`; see "Free placement" |
| `token.move` | `{id,x,y,free?}` | DM or player with `token.move`, visible token only |
| `token.update` | `{id,name?,x?,y?,size?,hidden?,locked?,conditions?,image?,ownerAccountId?,currentHp?,maxHp?,lightRadius?,visionRadius?,auras?}` | DM; owner with `token.edit` for `name`, `size`, `conditions`, `lightRadius`, and `auras` only |
| `token.remove` | `{id}` | DM; owner with `token.create` |
| `tokens.move` | `{moves:[{id,x,y}],free?}` | DM or player with `token.move`, visible tokens only; see "Token batches" |
| `tokens.update` | `{updates:[<token.update payload>]}` | As `token.update`, for each item |
| `tokens.remove` | `{ids:[id]}` | DM; owner with `token.create` |
| `tokens.duplicate` | `{ids:[id]}` | DM; owner with `token.create` |
| `fog.add` | `{id,mode,shape,points}` | DM |
| `fog.clear` | `{}` | DM |
| `fog.remove` | `{id}` | DM |
| `wall.add` | `{id,x1,y1,x2,y2}` | DM |
| `wall.remove` | `{id}` | DM |
| `drawing.add` | stroke `{id,kind:"stroke",color,width,points}`, shape `{id,kind:"line"\|"rect"\|"circle",color,width,points:[a,b]}`, or note `{id,kind:"text",color,x,y,text}` | DM or player with `drawing`; the server sets `owner` to the sender's account |
| `drawing.remove` | `{id}` | DM, or player with `drawing` for a drawing they own |
| `drawing.move` | `{id,dx,dy}` | As `drawing.remove`; the moved drawing must stay on the map |
| `drawing.clear` | `{mine}` | `mine: true` removes the sender's drawings: DM, or player with `drawing`. `mine: false` removes all drawings: DM only. The event adds `owner`, the sender's account |
| `map.set` | `{url,width,height,grid,feetPerGrid,gridVisible?,snap?,asset_id?,importWalls?}` | DM; with `asset_id`, the server checks the asset, sets `url`, and loads the asset's walls unless `importWalls` is `false` |
| `map.settings` | `{grid?,gridVisible?,snap?}` | DM; changes current map settings without clearing fog or drawings |
| `pointer.set` | `{x,y}` | DM or player with `map.pointer`; temporary map coordinates |
| `pointer.clear` | `{}` | DM or player; clears the sender's pointer |
| `pointer.ping` | `{x,y,focus?}` | DM or player with `map.pointer`; `focus` is DM only |
| `asset.add` | `{id,asset_id,kind,image,x,y,size?}` | DM; the server checks campaign access and resolves the image URL |
| `asset.update` | `{id,x?,y?,size?,free?}` | DM |
| `asset.remove` | `{id}` | DM |
| `dice.roll` | `{expression,mode?,hidden?,faces,throws?}` | DM or player with `dice.roll`; `hidden` DM only |
| `dice.history` | `{before}` (a roll id) | DM or player |
| `chat.send` | `{text,to?}` (`to` is a list of account IDs) | DM; player with `chat` for group or `chat.private` for private |
| `chat.history` | `{before}` (a message id) | DM or player |
| `combat.add` | `{id,name,init,mod?,tokenId?,hidden?}` | DM or player with `combat` for own entry |
| `combat.start` | `{entries:[{id,name,tokenId?,hidden?,mod?}]}` | DM; see "Initiative rolls" |
| `combat.roll` | `{ids?}` | DM any; player with `combat` on own entries |
| `combat.update` | `{id,name?,init?,tokenId?,hidden?}` | DM any; player with `combat` on own entry |
| `combat.remove` | `{id}` | DM any; player with `combat` on own entry |
| `combat.move` | `{id,dir}` (`-1` or `1`) | DM, across tied initiative only |
| `combat.conditions` | `{id,conditions:[{label,rounds}]}` | DM any; player with `combat` on own entry |
| `combat.turn` | `{action}` (`start`, `next`, `prev`, `end`) | DM; player with `combat` may use `next` on own active turn |
| `combat.clear` | `{}` | DM |
| `sync` | `{}` | DM or player |

Clients draw a placement with `kind` `effect` translucent, above props and under tokens. Players cannot select it, so a click goes to the token under it. The built-in effects (`/effects/*.svg`) are DM only in version 1.

Accepted changes use `{type:"event",rev,change:{type,payload}}`. Combat changes use `combat.set` with a role-specific view. `next` ticks conditions on the ending entry. `prev` does not restore them.

Invalid or forbidden messages return `{type:"error",for:<message type>,error}`. Denied capabilities return `permission denied: <capability>`.

## Initiative rolls

Each combat entry has `mod`, an initiative modifier from -20 to 20. Missing means 0. Old entries load with `mod:0`. The client sends it. The DM table uses the token owner's character sheet in the campaign: `initiative_bonus` when it is not 0, else the Dexterity modifier.

When the DM adds an entry with a `tokenId` and the token has an `ownerAccountId`, that account owns the entry. The owner can then end their own turn. Other DM entries belong to the DM.

`combat.start` adds every entry as `combat.add` does, with `init` ignored. The server then rolls `1d20 + mod` for each new entry with `crypto/rand` and sorts the order by initiative. Ties keep their order. If combat has not started, it sets round 1 and makes the first entry active. If combat is running, the round and the active turn stay. An invalid entry, or a total above 100 entries, rejects the whole message and changes nothing.

`combat.roll` rolls `1d20 + mod` again for the listed entries and sorts the order. Missing or empty `ids` means all entries for the DM, and the player's own entries for a player. A player who lists another entry gets `combat entry not found`. The active turn stays with the same entry.

Both send the usual `combat.set` event.

## Visibility

Player changes use `view.set` with visible tokens, visible props and effects (`assets`), current visibility cells, and explored cells. Players never receive walls or fog shapes. Their snapshot and each `view.set` have empty `walls` and `fog` lists. The client draws player fog from visibility cells. This event uses the same revision as the change.

The server sends `view.set` after token, wall, fog, asset, and map changes. Map setting changes also send `view.set`. A map replacement `view.set` also contains `drawings`. Players receive all other events unchanged. The server never sends tokens outside current visibility. It sends a prop or effect only when a visible cell overlaps its footprint. Without a map, players get all tokens, props, and effects.

Owned tokens provide vision to their owner. Token light provides shared vision. Radii use map grid squares. Walls block dynamic vision and light.

Each non-hidden owned token also reveals its square footprint cells to its owner, even with light and vision at zero.
The revealed footprint is at most 4 by 4 squares, centered on the token, because owners can resize their tokens.
This fallback requires a nonempty owner account. It changes neither radius and gives other players no fallback cells.
The cells reveal map pixels, unhidden token centers, and overlapping props under the existing filters.
Hidden tokens receive no fallback and remain unavailable to every player, including their owner.

DM reveal shapes add visible cells. DM hide shapes mask visible and explored cells in player views, except current visibility of owner footprint cells.
The owner footprint applies after manual fog. The DM uses Hidden to hide the token itself.
Saved exploration remains and returns when a hide shape is removed.

Visibility and exploration cells each cover 20 map pixels. Room state stores exploration by account. A map change clears walls and exploration. Legacy tokens load with zero numeric properties and empty auras.

The API requires radii from 0 to 60 squares (a larger radius returns `radius too large`), at most 4 auras per token, and non-negative max HP. Current HP must be between zero and max HP. Aura radius must be non-negative. Aura color must use `#RRGGBB`. Wall segments require distinct finite endpoints.

## Token batches

`tokens.move`, `tokens.update`, `tokens.remove`, and `tokens.duplicate` act on 1 to 200 tokens. The server checks every item. One failed item rejects the whole message and changes nothing. An accepted batch bumps the revision once and sends one event: `tokens.move {moves}` with the snapped positions, `tokens.update {updates}` with each item as `token.update` sends it, `tokens.remove {ids}`, or `tokens.duplicate {tokens}` with the full copies. Players get `view.set` instead, as for other token events.

`tokens.duplicate` copies each token one grid cell right and down, clamped to the map. The copy gets a new server ID and a numbered name (`Goblin` becomes `Goblin 2`, `Goblin 2` becomes `Goblin 3`). It keeps the owner, `hidden`, stats, and conditions. It is never locked. A player's copy belongs to that player.

`locked` tokens cannot move. `token.move`, `tokens.move`, and a `token.update` with `x` or `y` return `token is locked`, for the DM too. Only the DM sets `locked`.

`conditions` is a list of 5e SRD condition names: `blinded`, `charmed`, `deafened`, `exhaustion`, `frightened`, `grappled`, `incapacitated`, `invisible`, `paralyzed`, `petrified`, `poisoned`, `prone`, `restrained`, `stunned`, `unconscious`. Unknown or repeated names return an error. Old tokens load with `locked:false` and `conditions:[]`. Token conditions have no duration. Combat entries keep their own timed conditions (`combat.conditions`).

A player may change `name` (1 to 100 characters after trimming), `size`, `conditions`, `lightRadius`, and `auras` on a visible token they own, with `token.edit`. With `token.create`, they may duplicate or remove it. Any other field, or a token they do not own, returns an error.

## Free placement

`token.add` accepts an optional boolean `free`. Without it, the token lands at `x,y` after snapping, even on top of another token. With `free:true`, the server snaps `x,y`, then moves the token to the nearest position in whole grid steps where its footprint overlaps no other token, hidden tokens included, and fits on the map. A tie goes to the lower `x`, then the lower `y`. When no position is free, the token stays at the snapped `x,y`. A non-boolean `free` returns `invalid token`. The event payload holds the final position and does not contain `free`.

## Map measurements

`map.set` requires positive `width`, `height`, `grid`, and `feetPerGrid` values. A map asset uploaded from a Universal VTT file (`.dd2vtt`, `.uvtt`) stores its walls, and builtin maps can have walls too. `map.set` with that `asset_id` replaces the room walls with them, IDs `map-0`, `map-1`, and so on, in the same revision. The DM event payload has the map fields plus `walls`. Players get `view.set` with no walls. Walls come only from the asset: a `walls` field in the client payload is ignored. Portals load as plain walls. `feetPerGrid` defaults to 5 when an older saved map omits it.

Maps default `gridVisible` and `snap` to true, including older saved maps. `map.settings` accepts any nonempty subset of `grid`, `gridVisible`, and `snap`. It leaves the image, fog, walls, and drawings in place. Grid spacing defaults to 70 pixels if saved spacing is zero. The grid renders only when `gridVisible` is true.

Tokens and placed props or effects use one positive integer `size` in grid squares. Missing sizes default to one. A size must fit within both map dimensions. Old rectangular placements load with the larger dimension as their square size. The server snaps centers to the nearest valid grid position when `snap` is true, using the object's full footprint. A tie goes toward the higher coordinate. When `snap` is false, positions remain free, but sizes still use whole squares. Moves and resizes clamp the full footprint to the map. Changing settings does not move existing objects. Accepted move and resize events contain the server's coordinates.

`token.move`, `tokens.move`, and `asset.update` accept an optional boolean `free`. With `free:true` from the DM, the server clamps the footprint to the map and does not snap, even when `snap` is true. A player who sends `free:true` gets the error `only the DM may place off grid`. This `free` differs from the `free` of `token.add`.

Clients send `measure.set` with `{kind,points}`. `kind` is `line` or `range`. A line has 2 to 8 map-coordinate points: a start, up to six waypoints, and an end. A range has two points: the centre and an edge point. The server checks map bounds and assigns an ID. It sends `{type:"measure.set",measurement:{id,owner,kind,points,feet,radius?}}` to all room members. This message is temporary and does not change the room revision or saved room state. Errors include `map is not set`, `map scale is invalid`, `invalid measurement`, `invalid measurement kind`, and `measurement point is outside map bounds`.

The server snaps line points to the centers of full grid squares. A point in a partial edge square snaps to the nearest full square. It counts diagonal steps with alternating costs of one and two squares, then multiplies by `feetPerGrid`. It counts straight steps once. A line with waypoints counts each segment on its own, and `feet` is the sum of the segments. A range uses Euclidean distance from its center to its edge point. Its `radius` is in map coordinates and its `feet` value uses `feetPerGrid`.

Clients send `measure.clear` with `{}` when they finish. The server sends `{type:"measure.clear",id}` to all members. A disconnect or map change also clears that connection's measurement. New members receive active measurements after their snapshot. A client may leave its measurement in place after the drag ends and clear it later. The server keeps one measurement per connection, and a new `measure.set` replaces it. Measurements have no color field. Each client picks the owner color from the owner name (`ownerColor` in `frontend/src/lib/table/state.ts`). The server rejects an invalid measurement without changing the active measurement.

## Pointers

Clients send `pointer.set` with map coordinates `{x,y}` while the cursor is over the map. The server assigns a stable ID per connection, account name, role, and color. It sends `{type:"pointer.set",pointer:{id,account,name,role,color,x,y}}` to every other room member. It drops updates received less than 40 ms after the last accepted update. Pointers are temporary and do not change the room revision or saved state. All room members see every pointer, including pointers under fog.

Clients send `pointer.clear` with `{}` when the cursor leaves the map or the tab becomes hidden. The server sends `{type:"pointer.clear",id}` to every other room member. A disconnect, map change, or permission change that denies `map.pointer` also clears the pointer. New members receive active pointers after their snapshot. Players need `map.pointer` to set a pointer, and can always clear their own pointer. It is allowed by default. DMs bypass the permission check.

Clients send `pointer.ping` with map coordinates `{x,y}` to call attention to one spot. The server sends `{type:"pointer.ping",account,name,x,y,focus}` to every room member, the sender too. Pings are not stored. A point outside the map gets the error "pointer is outside map bounds". Players need `map.pointer`. Only the DM may send `focus:true`; a player gets the error "only the DM may focus players". With `focus`, each client pans its view to the point. A ping counts against the message budget.

## Limits

Each connection has a message budget: 80 messages at once, refilled at 40 per second. The DM has the same budget. `pointer.set` and `sync` do not count. A message over the budget has no effect. The first such message gets `{type:"error",for:<type>,error:"rate limited"}`. Later messages get no error until one is within the budget again. The connection stays open.

A room holds at most 500 tokens, 500 placements, 500 fog shapes, 2000 walls, 200 drawings, and 100 combat entries. An add over a cap gets an error such as `too many walls`. A room already over a cap keeps its state.

## Drawings

Snapshots carry `state.drawings`, in creation order. Drawings are in map coordinates, persist with the room, and render above fog. Each drawing carries `owner`, the account that drew it. A player needs the `drawing` capability to add or remove, and removes only their own drawings. A drawing with no `owner` (from before task 464) is removable by the DM only. `map.set` clears all drawings in the same revision. Clients treat a missing or null `drawings` as empty.
Limits: 200 drawings per room, ID up to 64 bytes. Colors: `#f5f5f5 #e5484d #f5a524 #30a46c #3e63dd #8e4ec6`. Stroke widths: 2, 4, 8. A stroke has 2 to 500 finite points. A shape has exactly 2 points: the ends of a line, opposite corners of a rect, or the centre and an edge point of a circle. A note has 1 to 200 characters. Duplicate or unknown IDs, other values, and other kinds return an error. There is no edit. Remove a note and add a new one. `drawing.move` shifts every point, or a note's `x` and `y`, by `dx` and `dy`. With a map set, a move that puts any point off the map returns an error.

## Player permissions

The capability keys are `token.move`, `token.edit`, `token.create`, `dice.roll`, `combat`, `map.measure`, `map.pointer`, `quest.status`, `chat`, `chat.private`, and `drawing`. Missing campaign defaults allow a capability.
Player overrides take precedence over campaign defaults. DMs bypass these checks.
With `combat` allowed, players may change their own entries and conditions. They may use `combat.turn` `next` on their own active turn.
Players cannot use `combat.move`, `combat.clear`, `combat.start`, or `combat.turn` `start`, `prev`, or `end`.

DM members can read or replace all permissions with `GET` and `PUT /api/campaigns/{id}/permissions`. Player members can `GET` it and receive only `{effective:{capability:boolean}}` for their own account, with no defaults and no other accounts' overrides. The `map.measure` capability allows players to use `measure.set`. Players can always clear their own measurement. The `map.pointer` capability allows players to use `pointer.set`. Players can always clear their own pointer. Both capabilities are allowed by default. DMs bypass player permissions.
PUT accepts `{defaults:{capability:boolean},overrides:{accountId:{capability:boolean}}}`.
It returns 400 for unknown capabilities or overrides for non-player accounts. It returns 403 for non-DMs.
After a change, the server sends each player `{type:"perms",perms:{...}}`.

## Quests

Campaign members read quests with `GET /api/campaigns/{id}/quests`. DMs receive hidden quests and objectives. Players receive only visible quests and objectives. DMs create quests with `POST /api/campaigns/{id}/quests`, update any quest fields with `PATCH /api/campaigns/{id}/quests/{quest}`, delete with `DELETE`, and reorder with `PUT /api/campaigns/{id}/quests/order` using `{ids:[questId,...]}`.

DMs add objectives with `POST /api/campaigns/{id}/quests/{quest}/objectives`, update or delete them at `/objectives/{objective}`, and reorder them with `PUT /objectives/order` using `{ids:[objectiveId,...]}`. Players with `quest.status` may patch only `{status}` on a visible quest and `{done}` on a visible objective. Hidden targets return 404. Every accepted write sends `{type:"quests.changed"}` to clients in an already loaded room; the event contains no quest data, so clients refetch the REST list.

## Game sessions

A game session is a scheduled play date. It is not a login session. All routes need login (401) and campaign membership (403).

| Method and path | Who | Body | Success |
|---|---|---|---|
| `GET /api/campaigns/{id}/game-sessions` | member | Optional `from` query parameter (RFC 3339, inclusive) | 200 `{"game_sessions":[GameSession...]}` |
| `POST /api/campaigns/{id}/game-sessions` | DM | `{title?, starts_at, ends_at?, notes?}` | 201 `GameSession` |
| `PATCH /api/campaigns/{id}/game-sessions/{session}` | DM | any of `title, starts_at, ends_at, notes, status` | 200 `GameSession` |
| `DELETE /api/campaigns/{id}/game-sessions/{session}` | DM | none | 204 |
| `PUT /api/campaigns/{id}/game-sessions/{session}/rsvp` | member | `{response}` | 200 `{account_id, response}` |
| `DELETE /api/campaigns/{id}/game-sessions/{session}/rsvp` | member | none | 204 |

Omit the title to use the first available numbered title, such as `Session 3`. Each membership in `GET /api/campaigns` includes `next_session_at`. It gives the first scheduled start at or after the current time, or `null`.

```json
{"id":"…","campaign_id":"…","title":"…","starts_at":"2026-12-01T02:00:00Z","ends_at":null,
 "notes":"","status":"scheduled","rsvps":[{"account_id":"…","display_name":"…","response":"yes"}]}
```

`starts_at` and `ends_at` are RFC 3339. `status` is `scheduled` or `cancelled`. `response` is `yes`, `no`, or `maybe`. The list is sorted by `starts_at`, then `id`.

The DM writes sessions. Every member writes only their own RSVP. Setting an RSVP on a cancelled session returns 409. Members can still clear their RSVP. The list excludes RSVPs of removed members. Every accepted write sends `{type:"game_sessions.changed"}` with no data. Clients refetch the REST list.

## Dice

The roller's client runs a deterministic physics simulation and reports the landed faces. The server cannot verify the physics. It validates the report and does not roll.

Trust: a modified client can choose its faces. The server checks only that each face is in range. This risk is accepted (Jimmy, 2026-11-14, task 377), because campaigns are invite-only and the table is friendly. Decide again before dnd-os gets public sign-up.

Notation is one or more `NdS` terms joined by `+`, then one optional signed modifier, for example `2d20+1d6+3`. It allows 1 to 20 dice in total, 2 to 100 sides, and modifiers from -100 to 100. `2d20kh1` and `2d20kl1` keep the higher or lower die. `mode` is `"adv"` or `"dis"`. It needs a pool of one d20 and rolls 2d20, so `d20` with `mode:"adv"` becomes `2d20kh1`. The notation and `mode` must agree.

`faces` holds one value per die, each from 1 to the die sides. A d100 is one value from 1 to 100. `throws` is the client's simulation record (seed, start poses, step count). It is optional, must be valid JSON, and may be up to 64 KB. Other clients replay it. The server stores it unchanged.

The server computes `total` (the kept die plus the modifier, or the sum plus the modifier), saves the roll, and broadcasts `{type:"dice.roll",roll:{id,roller_account_id,roller_name,expression,dice,modifier,total,mode,kept_index,hidden,throws,created_at}}`. `kept_index` is the kept die for `adv` and `dis`, else 0. Dice broadcasts do not include or change a map revision. A failed save sends an error to the roller and sends no roll to the room.

A DM may set `hidden:true`. Other roles get the error `only the DM can roll privately`. A hidden roll goes only to DM clients. Players receive `{type:"dice.secret",roller_name}`. Hidden rolls are saved with `hidden=true`. Snapshots and history pages leave them out for players.

Sheet rolls come from `POST /api/characters/{id}/rolls` (see `CHARACTERS.md`), not from the socket. The room commits an assigned sheet roll and broadcasts it once with the same `dice.roll` and `dice.secret` rules. The roll also has `sheet_details` `{sheet_id,character_name,selector,label,modifiers,health?}`. Snapshots and history pages include `sheet_details`. Rolls from the socket have none. A failed sheet roll sends no room event. Unassigned sheet rolls never reach a room.

`dice.history {before}` returns `{type:"dice.history",rolls,more}` to the requester. `rolls` holds up to 50 rolls older than the roll `before`, oldest first. `more` is true when older rolls remain.


## Chat

`chat.send {text,to?}` sends plain text to the campaign. The server trims text and accepts 1 to 1000 characters. Missing or empty `to` sends a group message. Group messages need `chat`. Private messages need 1 to 20 distinct current campaign members other than the sender. Private messages need `chat.private`. DMs bypass both capabilities.

The server stores a message before it sends `{type:"chat.message",message:{id,sender_account_id,sender_name,text,to,created_at}}`. Group messages go to all connected campaign members. Private messages go only to connected clients for the sender and listed recipients. DMs do not get access to private messages unless they participate. Offline recipients can load messages after reconnecting.

Snapshots include the latest 50 messages that the account can read, oldest first, in `messages`. `more_messages` reports whether older readable messages exist. `chat.history {before}` returns `{type:"chat.history",messages,more}` with up to 50 older readable messages, oldest first. Chat messages do not change the room revision. A failed save sends an error only to the sender. There is no edit, delete, or server read state.
