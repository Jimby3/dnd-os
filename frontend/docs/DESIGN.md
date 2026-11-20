# dnd-os design guide

## Direction

The whole app uses one dark theme: login, invite, campaigns, character sheets, feedback, and the table. It is clean and quiet, so the map and the people at the table stand out. Owlbear Rodeo is the reference for feel only. Do not copy its logo, name, or artwork.

- One dark theme. There is no light theme and no theme toggle.
- No fantasy trim: no parchment, paper texture, serif type, gold, tan, or ornament.
- Large radius on panels and controls.
- Elevation: account pages are flat (cards have a border, no shadow). Table chrome over the map uses `--shadow`. Menus and dialogs use `--shadow-modal`. Blur only panels that float over the map.
- Ration the accent. Use it for the primary action, the selection, and live state only. One primary button per form.
- Compact density. Icon buttons are about 40px, with a 44px touch target on phones.
- Motion is 120 to 180ms fades and color changes (`--motion`). `prefers-reduced-motion` turns it off.

## Surfaces and tokens

`src/app.css` owns every color and the base styles. Components use its tokens only.

| Token | Value | Use |
|---|---|---|
| `--bg` | `#14121f` | Page and table background, inputs |
| `--surface` | `#1d1a2c` | Raised panels, cards, menus, dialogs |
| `--control` | `#2a2640` | Secondary buttons, chips, hover on icon buttons |
| `--control-active` | `#39345a` | Hover on secondary buttons, pressed controls |
| `--line`, `--line-strong` | `#332f4d`, `#6e6896` | Separators; input and control borders |
| `--ink` | `#eeecf8` | Text |
| `--ink-muted` | `#aaa5c6` | Secondary text |
| `--accent`, `--accent-hover` | `#a996ff`, `#c0b2ff` | Primary actions, selection, active tool, focus ring |
| `--on-accent` | `#14121f` | Text on accent and danger fills |
| `--danger`, `--danger-hover` | `#ff8b8e`, `#ffa8aa` | Errors and destructive actions only |
| `--success`, `--warning` | `#7ed6a5`, `#f0c36a` | Status |

Measured text contrast (WCAG): `--ink` 15.8:1 on `--bg` and 12.4:1 on `--control`. `--ink-muted` 7.8:1 on `--bg` and 4.9:1 on `--control-active`. `--accent` 7.5:1 on `--bg`. `--on-accent` 7.5:1 on `--accent` and 8.2:1 on `--danger`. Keep new pairs at 4.5:1 or more for text.

- Primary buttons fill with `--accent`. Secondary buttons are tonal (`--control`). Ghost and icon buttons are transparent until hover. Do not outline a button in a color.
- The focus ring is `--focus`: a `--bg` gap, then an `--accent-hover` ring.
- Use the spacing, type, radius, shadow, motion, and z-index tokens before adding local values.
- Spacing is a 4px grid: `--space-1` 0.25rem, `--space-2` 0.5rem, `--space-3` 1rem, `--space-4` 1.5rem, `--space-5` 2rem, `--space-6` 3rem.
- Sizes: `--page-width` (68rem) for account pages, `--panel-width` (28rem) for public forms, `--control-height-sm` (2rem) for small buttons. `--radius-round` (50%) for circles.
- Browser surfaces follow the theme: `accent-color`, `caret-color`, and `scrollbar-color` are set on the root.
- `.sr-only` in `app.css` hides text visually and keeps it for screen readers. Do not copy it into a component.
- The `--table-*` and `--surface-table*` tokens alias the shared tokens for the table components. `--table-panel` is `--surface` at 90% opacity, and `--table-blur` blurs the map under it.
- The Pixi canvas and dice scene read their colors from these tokens through `getComputedStyle` (see `MapCanvas.svelte`).

## Type

Use Figtree for all text. It is self-hosted through `@fontsource-variable/figtree`, so the app makes no font CDN request. `--font` holds the stack.

- Regular (400) for body text. Medium (`--weight-medium`, 500) for labels, buttons, and headings. Use `--weight-bold` (600) only for large numbers such as a dice total.
- Use the `--text-*` scale. Headings are sentence case. Do not use all-caps headings or labels.
- Token name labels on the canvas also use `--font`.

## Components

Use the small components in `src/lib/ui/` for shared patterns:

- `Button` for actions and action links.
- `Field` for a label, control, hint, and inline error.
- `Panel` for focused public forms.
- `Card` for campaign and supporting content.
- `Alert` for page and form status.
- `Badge` for membership roles.
- `CopyField` for an invite URL with copy feedback.
- `PageShell` for signed-in navigation, breadcrumbs, and page content.
- `Switch` for a setting that applies at once. It is a `role="switch"` button with a 44px tap target.
- `Segmented` for one choice from two to four short options. It is a radio group. Pass `short` labels for phones.
- `EmptyState` for a list with nothing in it. It says what to do next.
- `SaveState` for the "Saving…", "Saved", and "Couldn't save · Retry" line of a page that saves on change.

Do not add a component for a one-off layout. Add a shared component when another page needs the same behavior and structure.

## Navigation and layout

Signed-in account pages use a slim top bar with the dnd-os home link and a native details menu for the account actions. Show breadcrumbs below the bar. Keep `/login`, `/invite/*`, and `/campaigns/*/table` outside this shell.

Use one main heading per page. Do not put an eyebrow line above a heading. The breadcrumb is a trail of `{ href, label }` items from the root layout. Hide it on the home page. Group related content with clear section headings. On phone screens, stack columns and controls. Keep tap targets at least 44px high.

## Forms and accessibility

- Keep server validation so forms work without JavaScript.
- Keep each input's label and autocomplete value.
- Show errors beside fields when the field is known. Also show a summary alert.
- Focus the first invalid input after an enhanced form response.
- Disable submit controls during a request and show a working label, such as "Logging in…".
- Submit buttons keep their natural width and align to the start of the form. Do not stretch a button to the form width on desktop.
- Body links are `--ink` with a `--line-strong` underline. Hover turns the underline to `--accent`.
- Hover styles go inside `@media (hover: hover)`. Press feedback (`scale: 0.96`) goes inside `prefers-reduced-motion: no-preference`.
- Use native links, buttons, forms, details, and select controls.
- Preserve visible keyboard focus. Do not rely on color alone to communicate status.
- Check pages with axe-core and review desktop and phone screenshots.

## Table

The table uses the `--bg` surface. A vertical tool bar sits at the left
(`lib/table/tools.ts` defines the tools). Everyone gets Move, Pan, Draw,
Measure, Pointer, Text, Undo, and Redo. The DM also gets Fog and Walls below a
separator line, and panel buttons for Tokens, Props, Map, Scenes, and
Shapes. A
tool the DM turned off stays visible with `aria-disabled`. Each tool has a
letter key and each mode a digit key. The active tool's options show at the
top center. DM panels open beside the tool bar on desktop and above it on
phones. Everyone gets zoom and fit controls at the lower right. Phones show
only Fit, because pinch zooms. Keep the canvas interactive area full-screen and preserve its
screen-reader token list and map-rendered status.

Outside combat the table shows no initiative chrome. The DM gets one "Start
combat" button at the top right, and players get nothing. Start combat uses
the selected tokens, or every token when none is selected. The selection bar
and the item menu also have "Start combat", and "Add to combat" in combat.
The server rolls initiative with each token owner's sheet modifier. In combat
a compact turn strip under the panel buttons shows the round, the active
combatant, and up to six portraits in turn order from the current one, with
"+N" for the rest. The current portrait has an accent ring. A hidden entry has
a dashed edge (DM only). The DM gets Previous and Next. A player gets "End
turn" on their own turn. The strip opens the initiative list (`I` too; players
only in combat). The list has "+" for a manual entry and "Roll for all". Rows expand for combat
controls, conditions, and token links. Players see their own editable entries
when the campaign grants the `combat` permission. The active token has an accent
ring, and a hovered tracker row highlights its linked token in green.

A round accent dice button sits at the bottom left. It opens a tool
column beside it. Click a die icon to add one to the pool. The count sits at
the icon's top right. A − button at its top left removes one, and right-click
does the same. Below the dice are icon tools: modifier and advantage (a
flyout), private roll (DM only, an eye), roll history (a flyout), and clear
dice (removes the 3D dice from the table). A one-line readout, like
`2d20 + 1d6 + 5`, sits above Roll and Reset. Rolling clears the pool and
closes the column. Advantage works only with a single d20. The history flyout
lists rolls newest first with roller, time ago, expression, faces, total, and a
private marker. The roller's own rows have "Roll again". Older rolls load on
scroll. On phones the flyouts open as sheets across the table. Dice roll in
a full-screen canvas with pointer events off. The canvas fades after a few
seconds, and `prefers-reduced-motion` skips it. When the dice rest, a
result card shows top center: roller, expression, faces, total, and a Natural 20
or Natural 1 tag. A crit uses a double border and a fumble a dashed border, so
color is not the only cue. Click the card to dismiss it. Kept dice are
highlighted and dropped dice are dimmed.
Keep the bottom right for the zoom cluster and the top right for initiative.

### Tokens on the canvas

The DM drags a token tile from the Tokens panel onto the map. A ghost follows the pointer, and the cell under it is outlined. The token lands on that cell. Pressing a tile (click, Enter, or Space) adds the token on the nearest free cell to the view center (`token.add` with `free:true`). The optional name field overrides the preset name. A duplicate name gets a number: Goblin, Goblin 2. Each token shows its name in a dark pill below it, in `--font` and table tokens. The pill keeps a 10 to 14 px screen size, hides when the token is under 20 screen px, and cuts long names with an ellipsis. Middle-mouse drag and Space drag pan in every tool.

### Measuring

The Measure tool (`M`) has Line and Range modes, a Keep toggle, and Clear in the tool options. A drag measures from the press to the pointer. On desktop a click without a drag, or Shift on release, keeps a line going: each click adds a waypoint (8 points at most) and a double-click ends it. Phones have no waypoints. With Keep on, the measurement stays on the map for everyone until its owner clears it with Clear, Escape in the Measure tool, a new measurement, or Keep off. A pill at the end point shows "30 ft · 6 sq". Each measurement draws in its owner's color (`--owner-1` to `--owner-6`, picked from the name by `ownerColor` in `state.ts`), and the pill shows the owner name when someone else measures. A token drag shows the distance moved in the same pill, on the dragger's screen only, and hides the selection bar. Screen readers get the `aria-live` "Active measurements" list.

### Pointers and pings

With the Pointer tool (`Q`), others see a dot, the user's name, and a short trail in the owner color (`ownerColor`). The user's own pointer shows too. A pointer fades 2 s after its last update. A long-press (500 ms) on the empty map pings: three rings expand for 1.5 s in the sender's color. Double-click also pings on desktop. Pings work in Move, Pan, and Pointer only, because Draw, Text, Measure, Walls, and Fog use clicks to place points. A long-press on a token, prop, or drawing does not ping. On touch, a long-press on a token opens the item menu. The DM's Shift+ping, or a ping with "Focus players" on, pans each player view to the point. The tool options have "Show pointers" (local) and "Focus players" (DM). With `prefers-reduced-motion`, a ping is one static ring. Screen readers get one `aria-live` line, "<name> pinged the map".

### Selection and the item menu

In the Move tool a click selects a token and Shift+click adds or removes one. A drag on the empty map draws a selection box; Shift adds to the selection. The box skips locked tokens. Ctrl+A selects every unlocked token. A drag moves every unlocked selected token as a group. Selected tokens have an accent ring. Name pills and condition pills draw in one label layer above every token, so no token covers a label. The name pill sits on the bottom edge of the token's cell. The condition pill sits on the top edge of the cell, inside it, so it never meets the name of the token above. A pill is never wider than its cell and ends a long text with an ellipsis. The condition pill shows the first condition in full and "+N" for the rest ("Prone +2"), and the DM also sees "Locked". The screen-reader token list and the item menu list every condition.

The selection bar (`SelectionBar.svelte`, `role="toolbar"`) floats above the selected tokens, or below them near the top edge. It holds icon buttons for Rename, Conditions, Hide, Lock, Duplicate, Delete, and More. Arrow keys move between them.

The item menu (`ItemMenu.svelte`, `role="menu"`) opens on right-click, a 500 ms touch hold, Shift+F10, the ContextMenu key, or More. Submenus (Size, Conditions) and small editors (Rename, Hit points, Delete confirm) replace the list in place, with a Back row. Arrow keys, Home, End, and type-ahead move focus. Escape goes back, then closes. A pointer down outside closes it. Delete removes the selection: the DM gets a toast and Ctrl+Z undo, a player confirms in the menu. A player sees only actions on owned tokens (`selection.ts` `tokenActions`; the server checks the same rules).

Both are anchored popovers: `position: fixed` with `left` and `top` set from JS, clamped to the viewport, like the tooltip. They render last in the `popovers` snippet of `TableLayout`, inside the `main` landmark, so they paint above every region. The bar uses `--z-panel` and the menu `--z-popover`.

## Table layout

`lib/table/TableLayout.svelte` owns placement on the table page. It is a CSS grid over the map. Each panel renders into one named region snippet. The map is the product. Chrome stays thin, at the edges, and closed by default.

| Region | Panel |
|---|---|
| `map` (back layer) | `MapCanvas` and the empty-map card. A pointer down on this layer calls `onmapdown`. |
| `topLeft` | `HeaderChip`: back link, campaign and scene, connection dot, More menu (Send feedback) |
| `topCenter` | `ToolOptions` for the active tool, the drawings list (`DrawPanel`) when its toggle is on, then `Toasts` |
| `rail` | `ToolBar` for every role, then the open DM panel (`Rail`: Tokens, Props, Map, Scenes, Shapes) beside it. The grid align tool is a modal `<dialog>` (`GridAlign.svelte`). |
| `topRight` | "Start combat" (DM, no combat), then `PanelButtons`: Chat (unread badge), Character (viewer with a sheet to roll), and Edit token (DM, when a token is selected) |
| `side` | `TurnStrip` in combat, then the open right panel: Initiative, Chat, Character (`CharacterPanel`), or `TokenMenu` |
| `bottomLeft` | `DiceDock`. The dice tray and flyouts are popovers beside the dice button. On phones the tray is a sheet and the bar opens it. |
| `bottomRight` | Zoom controls |
| `bottomBar` | `PhoneBar`, phones only. Hidden on desktop. |
| At the item (outside the grid) | `SelectionBar` over the selected tokens and `ItemMenu` at the pointer. See "Selection and the item menu". |
| `overlay` (front layer) | `DiceOverlay`: dice canvas and roll banner. It ignores pointer events except the banner. |

- One panel per side. The left side holds one DM panel or the dice tray. The right side holds Initiative, Chat, or the token menu. Opening a panel closes the other panel on the same side.
- Escape closes the open panel and returns focus to the button that opened it. A pointer down on the map closes both sides. The token menu closes when the selection clears.
- Keys: `I` toggles Initiative, `C` toggles Chat, `S` toggles Character. Tool keys are in `tools.ts`.
- Chat (`Chat.svelte`): a "To" chip opens an inline recipient menu (`menuitemcheckbox` per member, "DM only"). The chip keeps its recipients between messages. A private message shows a lock and its recipients, and a Reply button sets the chip to the sender. `/w name message` whispers to the member whose name starts with `name`; helpers are in `chat.ts`.
- Every table panel uses `TablePanel.svelte`: the shared box, a scrolling body, and a close button. The first `h2` in the body is the title.
- Confirmations and server errors are toasts (`toast()` in `toast.svelte.ts`). A panel does not keep its own status line. Errors stay longer and have a dismiss button.
- Icon buttons opt in to the shared tooltip with `data-tip="Name (key)"` and `data-tip-side`. Keep the `aria-label` on the button. The tooltip is visual only.
- A region stacks its panels with a gap. Panels never overlap by position. Popovers (dice tray, DM panels) may cover other regions.
- Do not use `position: absolute` or pixel offsets on a panel. `npm run lint` rejects them.
- Z-index tokens: `--z-panel` for regions, `--z-popover` for the rail and dice regions, `--z-dice` for the overlay, `--z-banner`, `--z-toast` for the top centre, `--z-chrome`.
- `--gutter` sets the outer padding and the gap between regions: 18px on desktop, 8px on phones.
- On desktop, `topCenter` spans the first two rows and `rail` spans the left and center columns. Tall tool options do not move the tool bar, and an open DM panel does not widen the left column. On a short screen the tool bar uses `--table-control-compact`.
- On phones (600px and less) the header has the top row. In combat the turn strip sits below it. Tool options and toasts get the next row. The map fills the screen.
- A phone has one bottom bar (`PhoneBar.svelte`, `--table-bar-height` plus `--safe-bottom`) and no other panel buttons. It is a `toolbar` with arrow-key focus. Left to right: Tools (current tool icon), Dice, Chat (unread badge), Character (viewer with a sheet to roll), Initiative (DM) or Turn (player) in combat, "Start combat" (DM, outside combat), and DM.
- Each bar button opens one sheet (`--table-sheet-height`) above the bar. Another button replaces it. A second tap, the close button, Escape, a tap on the map, or a swipe down on the sheet handle closes it.
- Sheets: Tools is the tool grid (`ToolBar layout="grid"`). Picking a tool closes it. Dice is the dice tray in a `TablePanel`; Roll closes it. Character is `CharacterPanel` in a `TablePanel`. DM is the open DM panel with a tab row (Tokens, Props, Map, Scenes, Shapes) at the top. It remembers the last tab.
- A panel title (the first `h2`) sticks to the top while the body scrolls. The close button sits on it and never covers content.
- A new table panel goes into a region snippet in the table page. Add a region to `TableLayout` only when no region fits.

## Review

Check at 1400px desktop width and at 360, 390, and 430px phone widths. Confirm clear navigation, readable contrast, useful empty and error states, no horizontal overflow, and correct focus order.
