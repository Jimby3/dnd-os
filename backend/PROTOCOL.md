# WebSocket room protocol

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends `{type:"snapshot",state:{rev,map,tokens,fog,combat},rolls:[...]}` after connection and after each `sync` request. `rolls` contains the latest 50 campaign rolls, oldest first. Players do not receive tokens or combat entries with `hidden: true`; a hidden active turn is sent as `active:"",masked:true`.

Clients send JSON objects with `type` and `payload` fields:

| Type | Payload | Permission |
| --- | --- | --- |
| `token.add` | `{id,name,x,y,hidden,image}` | DM |
| `token.move` | `{id,x,y}` | DM or player, visible token only |
| `token.update` | `{id,name,hidden,image}` | DM |
| `token.remove` | `{id}` | DM |
| `fog.add` | `{id,mode,shape,points}` | DM |
| `fog.clear` | `{}` | DM |
| `fog.remove` | `{id}` | DM |
| `map.set` | `{url,width,height,grid}` | DM |
| `dice.roll` | `{expression}` | DM or player |
| `combat.add` | `{id,name,init,tokenId?,hidden?}` | DM or player for own entry |
| `combat.update` | `{id,name?,init?,tokenId?,hidden?}` | DM any; player own |
| `combat.remove` | `{id}` | DM any; player own |
| `combat.move` | `{id,dir}` (`-1` or `1`) | DM, across tied initiative only |
| `combat.conditions` | `{id,conditions:[{label,rounds}]}` | DM any; player own |
| `combat.turn` | `{action}` (`start`, `next`, `prev`, `end`) | DM; player `next` on own turn |
| `combat.clear` | `{}` | DM |
| `sync` | `{}` | DM or player |

Accepted changes are broadcast as `{type:"event",rev,change:{type,payload}}`. Combat changes use `combat.set` with a complete role-specific view. `next` ticks counted conditions on the ending entry; `prev` does not restore them. Invalid or forbidden changes return `{type:"error",error}`. A token hidden by the DM produces `token.remove` for players; unhidden tokens produce `token.add`. Coordinates and shapes are stored as supplied. The server does not calculate vision or fog geometry.

Dice notation accepts `dS` or `NdS` with one optional signed modifier. It allows 1 to 20 dice, 2 to 100 sides, and modifiers from -100 to 100. The server normalizes omitted counts to `1dS`, rolls with `crypto/rand`, saves the result, then broadcasts `{type:"dice.roll",roll:{id,roller_account_id,roller_name,expression,dice,modifier,total,created_at}}`. Dice broadcasts do not include or change a map revision. A failed save sends an error to the roller and sends no roll to the room.
