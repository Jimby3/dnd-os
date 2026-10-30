# WebSocket room protocol

Connect to `GET /ws?campaign=<campaign UUID>` with the `session` cookie from login. The browser origin must appear in `WS_ORIGINS` when that setting is non-empty.

The server sends a `snapshot` after connection and after each `sync` request. A snapshot contains `rev`, `map`, `tokens`, and `fog`. Players do not receive tokens with `hidden: true`.

Clients send JSON objects with `type` and `payload` fields:

| Type | Payload | Permission |
| --- | --- | --- |
| `token.add` | `{id,name,x,y,hidden,image}` | DM |
| `token.move` | `{id,x,y}` | DM or player, visible token only |
| `token.update` | `{id,name,hidden,image}` | DM |
| `token.remove` | `{id}` | DM |
| `fog.add` | `{id,mode,shape,points}` | DM |
| `fog.clear` | `{}` | DM |
| `map.set` | `{url,width,height,grid}` | DM |
| `sync` | `{}` | DM or player |

Accepted changes are broadcast as `{type:"event",rev,change:{type,payload}}`. Invalid or forbidden changes return `error` with a message. A token hidden by the DM produces `token.remove` for players; unhidden tokens produce `token.add`. Coordinates and shapes are stored as supplied. The server does not calculate vision or fog geometry.
