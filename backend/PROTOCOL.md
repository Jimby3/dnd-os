# WebSocket room protocol

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a snapshot after connection and after each `sync` request. Each snapshot contains `state`, `rolls`, `more_rolls`, and, for players, `perms`.
The `rolls` field contains the latest 50 campaign rolls, oldest first. Players do not receive hidden rolls. `more_rolls` is true when older rolls may exist. Players receive only their own effective `perms` map.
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
| `dice.roll` | `{expression,mode?,hidden?,faces,throws?}` | DM or player with `dice.roll`; `hidden` DM only |
| `dice.history` | `{before}` (a roll id) | DM or player |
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

## Dice

The roller's client runs a deterministic physics simulation and reports the landed faces. The server cannot verify the physics. It validates the report and does not roll.

Notation is `dS` or `NdS` with one optional signed modifier. It allows 1 to 20 dice, 2 to 100 sides, and modifiers from -100 to 100. `2d20kh1` and `2d20kl1` keep the higher or lower die. `mode` is `"adv"` or `"dis"`. It needs a d20 and rolls 2d20, so `d20` with `mode:"adv"` becomes `2d20kh1`. The notation and `mode` must agree.

`faces` holds one value per die, each from 1 to the die sides. A d100 is one value from 1 to 100. `throws` is the client's simulation record (seed, start poses, step count). It is optional, must be valid JSON, and may be up to 64 KB. Other clients replay it. The server stores it unchanged.

The server computes `total` (the kept die plus the modifier, or the sum plus the modifier), saves the roll, and broadcasts `{type:"dice.roll",roll:{id,roller_account_id,roller_name,expression,dice,modifier,total,mode,kept_index,hidden,throws,created_at}}`. `kept_index` is the kept die for `adv` and `dis`, else 0. Dice broadcasts do not include or change a map revision. A failed save sends an error to the roller and sends no roll to the room.

A DM may set `hidden:true`. Other roles get the error `only the DM can roll privately`. A hidden roll goes only to DM clients. Players receive `{type:"dice.secret",roller_name}`. Hidden rolls are saved with `hidden=true`. Snapshots and history pages leave them out for players.

`dice.history {before}` returns `{type:"dice.history",rolls,more}` to the requester. `rolls` holds up to 50 rolls older than the roll `before`, oldest first. `more` is true when older rolls remain.
