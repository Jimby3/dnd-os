# WebSocket room protocol

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a snapshot after connection and after each `sync` request. Each snapshot contains `state`, `rolls`, and, for players, `perms`.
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
| `map.set` | `{url,width,height,grid,feetPerGrid}` | DM |
| `dice.roll` | `{expression}` | DM or player with `dice.roll` |
| `combat.add` | `{id,name,init,tokenId?,hidden?}` | DM or player with `combat` for own entry |
| `combat.update` | `{id,name?,init?,tokenId?,hidden?}` | DM any; player with `combat` on own entry |
| `combat.remove` | `{id}` | DM any; player with `combat` on own entry |
| `combat.move` | `{id,dir}` (`-1` or `1`) | DM, across tied initiative only |
| `combat.conditions` | `{id,conditions:[{label,rounds}]}` | DM any; player with `combat` on own entry |
| `combat.turn` | `{action}` (`start`, `next`, `prev`, `end`) | DM; player with `combat` may use `next` on own active turn |
| `combat.clear` | `{}` | DM |
| `sync` | `{}` | DM or player |

Accepted changes are broadcast as `{type:"event",rev,change:{type,payload}}`. Combat changes use `combat.set` with a complete role-specific view. `next` ticks counted conditions on the ending entry; `prev` does not restore them. Invalid or forbidden client messages return `{type:"error",for:<message type>,error}`. A denied capability returns `{type:"error",for:<message type>,error:"permission denied: <capability>"}`. A token hidden by the DM produces `token.remove` for players; unhidden tokens produce `token.add`. Coordinates and shapes are stored as supplied. The server does not calculate vision or fog geometry.

## Map measurements

`map.set` requires positive `width`, `height`, `grid`, and `feetPerGrid` values. `feetPerGrid` defaults to 5 when an older saved map omits it.

Clients send `measure.set` with `{kind,points}`. `kind` is `line` or `range`. Each measurement has two map-coordinate points. The server checks map bounds and assigns an ID. It sends `{type:"measure.set",measurement:{id,owner,kind,points,feet,radius?}}` to all room members. This message is temporary and does not change the room revision or saved room state. Errors include `map is not set`, `map scale is invalid`, `invalid measurement`, `invalid measurement kind`, and `measurement point is outside map bounds`.

The server snaps line points to grid-square centers. It counts diagonal steps with alternating costs of one and two squares, then multiplies by `feetPerGrid`. It counts straight steps once. A range uses Euclidean distance from its center to its edge point. Its `radius` is in map coordinates and its `feet` value uses `feetPerGrid`.

Clients send `measure.clear` with `{}` when they finish. The server sends `{type:"measure.clear",id}` to all members. A disconnect or map change also clears that connection's measurement. New members receive active measurements after their snapshot. The server rejects an invalid measurement without changing the active measurement.

## Player permissions

The capability keys are `token.move`, `dice.roll`, and `combat`. Missing campaign defaults allow a capability.
Player overrides take precedence over campaign defaults. DMs bypass these checks.
With `combat` allowed, players may change their own entries and conditions. They may use `combat.turn` `next` on their own active turn.
Players cannot use `combat.move`, `combat.clear`, or `combat.turn` `start`, `prev`, or `end`.

DM members can read or replace all permissions with `GET` and `PUT /api/campaigns/{id}/permissions`. The `map.measure` capability allows players to use `measure.set` and `measure.clear`. It is allowed by default. DMs bypass player permissions.
PUT accepts `{defaults:{capability:boolean},overrides:{accountId:{capability:boolean}}}`.
It returns 400 for unknown capabilities or overrides for non-player accounts. It returns 403 for non-DMs.
After a change, the server sends each player `{type:"perms",perms:{...}}`.

Dice notation accepts `dS` or `NdS` with one optional signed modifier. It allows 1 to 20 dice, 2 to 100 sides, and modifiers from -100 to 100. The server normalizes omitted counts to `1dS`, rolls with `crypto/rand`, saves the result, then broadcasts `{type:"dice.roll",roll:{id,roller_account_id,roller_name,expression,dice,modifier,total,created_at}}`. Dice broadcasts do not include or change a map revision. A failed save sends an error to the roller and sends no roll to the room.
