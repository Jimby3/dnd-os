# WebSocket room protocol

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a snapshot after connection and after each `sync` request.
Each snapshot contains `state` and `rolls`. Player snapshots also contain `perms`.
The `rolls` field contains the latest 50 campaign rolls, oldest first.
Players receive only their own effective `perms` map. DM snapshots omit `perms`.
Player snapshots include visible tokens, current visibility cells, and persistent exploration cells.
They omit hidden tokens and combat entries. They omit other accounts’ exploration data.
A hidden active turn uses `active:"",masked:true`.

Clients send JSON objects with `type` and `payload` fields:

| Type | Payload | Permission |
| --- | --- | --- |
| `token.add` | `{id,name,x,y,hidden,image,ownerAccountId,currentHp,maxHp,lightRadius,visionRadius,auras}` | DM |
| `token.move` | `{id,x,y}` | DM or player with `token.move`, visible token only |
| `token.update` | `{id,name,hidden,image,ownerAccountId,currentHp,maxHp,lightRadius,visionRadius,auras}` | DM |
| `token.remove` | `{id}` | DM |
| `fog.add` | `{id,mode,shape,points}` | DM |
| `fog.clear` | `{}` | DM |
| `fog.remove` | `{id}` | DM |
| `wall.add` | `{id,x1,y1,x2,y2}` | DM |
| `wall.remove` | `{id}` | DM |
| `map.set` | `{url,width,height,grid}` | DM |
| `dice.roll` | `{expression}` | DM or player with `dice.roll` |
| `combat.add` | `{id,name,init,tokenId?,hidden?}` | DM or player with `combat` for own entry |
| `combat.update` | `{id,name?,init?,tokenId?,hidden?}` | DM any; player with `combat` on own entry |
| `combat.remove` | `{id}` | DM any; player with `combat` on own entry |
| `combat.move` | `{id,dir}` (`-1` or `1`) | DM, across tied initiative only |
| `combat.conditions` | `{id,conditions:[{label,rounds}]}` | DM any; player with `combat` on own entry |
| `combat.turn` | `{action}` (`start`, `next`, `prev`, `end`) | DM; player with `combat` may use `next` on own active turn |
| `combat.clear` | `{}` | DM |
| `sync` | `{}` | DM or player |

Accepted changes use `{type:"event",rev,change:{type,payload}}`. Combat changes use `combat.set` with a role-specific view. `next` ticks conditions on the ending entry. `prev` does not restore them.

Invalid or forbidden messages return `{type:"error",for:<message type>,error}`. Denied capabilities return `permission denied: <capability>`.

## Visibility

Player changes use `view.set` with visible tokens, current visibility cells, explored cells, walls, and fog shapes. This event uses the same revision as the change.

The server sends `view.set` after token, wall, fog, and map changes. The server never sends tokens outside current visibility.

Owned tokens provide vision to their owner. Token light provides shared vision. Radii use map grid squares. Walls block dynamic vision and light.

DM reveal shapes add visible cells. DM hide shapes mask visible and explored cells in player views. Saved exploration remains and returns when a hide shape is removed.

Visibility and exploration cells each cover 20 map pixels. Room state stores exploration by account. A map change clears walls and exploration. Legacy tokens load with zero numeric properties and empty auras.

The API requires non-negative radii and max HP. Current HP must be between zero and max HP. Aura radius must be non-negative. Aura color must use `#RRGGBB`. Wall segments require distinct finite endpoints.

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
