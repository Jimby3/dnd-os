# dnd-os design guide

## Direction

Use a restrained fantasy parchment style. Keep the interface professional, readable, and easy to navigate. Use warm neutral surfaces, thin borders, serif headings, and small details. Avoid ornate frames and heavy decoration.

## Surfaces and tokens

`src/app.css` owns the global design tokens and base styles.

- Account pages use light parchment by default, with a dark theme option. Both use `--paper`, `--paper-raised`, and `--paper-deep`.
- The first visit follows the device color preference. The theme control saves a manual choice in local storage.
- The table uses `--surface-table` and `--surface-table-raised` behind its parchment controls.
- Use `--ink` for text and `--ink-muted` for supporting text. Keep text contrast strong.
- Use `--line` for separators and `--line-strong` for control borders.
- Use `--accent` for primary actions and `--danger` for errors.
- Use the spacing, type, radius, shadow, and focus tokens in `app.css` before adding local values.
- The paper uses a faint CSS gradient and noise filter. Do not add image texture assets.

## Type

Use Cormorant Garamond for headings. Use Source Serif 4 for body text. Both fonts are self-hosted through `@fontsource`. Keep body copy at a readable size and line height.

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

Do not add a component for a one-off layout. Add a shared component when another page needs the same behavior and structure.

## Navigation and layout

Signed-in account pages use a slim top bar with the dnd-os home link and a native details menu for the account actions. Show breadcrumbs below the bar. Keep `/login`, `/invite/*`, and `/campaigns/*/table` outside this shell.

Use one main heading per page. Group related content with clear section headings. On phone screens, stack columns and controls. Keep tap targets at least 44px high.

## Forms and accessibility

- Keep server validation so forms work without JavaScript.
- Keep each input's label and autocomplete value.
- Show errors beside fields when the field is known. Also show a summary alert.
- Focus the first invalid input after an enhanced form response.
- Disable submit controls during a request and show a working label.
- Use native links, buttons, forms, details, and select controls.
- Preserve visible keyboard focus. Do not rely on color alone to communicate status.
- Check pages with axe-core and review desktop and phone screenshots.

## Table

The table uses the dark ink surface. A vertical tool bar sits at the left
(`lib/table/tools.ts` defines the tools). Everyone gets Move, Pan, Draw,
Measure, Pointer, Text, Undo, and Redo. The DM also gets Fog and Walls below an
accent line, and panel buttons for Tokens, Asset library, Map, Scenes, and
Shapes. A
tool the DM turned off stays visible with `aria-disabled`. Each tool has a
letter key and each mode a digit key. The active tool's options show at the
top center. DM panels open beside the tool bar on desktop and above it on
phones. Everyone gets zoom and fit controls at the lower right. Keep the canvas interactive area full-screen and preserve its
screen-reader token list and map-rendered status.

The initiative tracker sits on the right in a parchment panel. Its native
details summary shows the round and active combatant. Rows expand for combat
controls, conditions, and token links. Players see their own editable entries
when the campaign grants the `combat` permission. The active token has a gold
ring, and a hovered tracker row highlights its linked token in green.

A round gold dice button sits at the bottom left. It opens a parchment tool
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
seconds, and `prefers-reduced-motion` skips it. When the dice rest, a parchment
result card shows top center: roller, expression, faces, total, and a Natural 20
or Natural 1 tag. A crit uses a double border and a fumble a dashed border, so
color is not the only cue. Click the card to dismiss it. Kept dice are
highlighted and dropped dice are dimmed.
Keep the bottom right for the zoom cluster and the top right for initiative.

### Tokens on the canvas

The DM drags a token tile from the Tokens panel onto the map. A ghost follows the pointer, and the cell under it is outlined. The token lands on that cell. Pressing a tile (click, Enter, or Space) adds the token on the nearest free cell to the view center (`token.add` with `free:true`). The optional name field overrides the preset name. A duplicate name gets a number: Goblin, Goblin 2. Each token shows its name in a dark pill below it, in a sans-serif system stack and table tokens. The pill keeps a 10 to 14 px screen size, hides when the token is under 20 screen px, and cuts long names with an ellipsis. Middle-mouse drag and Space drag pan in every tool.

## Table layout

`lib/table/TableLayout.svelte` owns placement on the table page. It is a CSS grid over the map. Each panel renders into one named region snippet.

| Region | Panel |
|---|---|
| `map` (back layer) | `MapCanvas` and the empty-map hint |
| `topLeft` | Header (back link, status, Feedback) |
| `topCenter` | `ToolOptions`: the mode groups and settings of the active tool |
| `rail` | `ToolBar` for every role, then the DM `Rail` panels (Tokens, Asset library, Map, Scenes, Shapes) beside it. The grid align tool is a modal `<dialog>` (`GridAlign.svelte`). |
| `topRight` | `TopRightTabs`: Initiative, Chat (unread badge), and Token (DM, when a token is selected) |
| `bottomLeft` | `DiceDock`. The tool column and flyouts are popovers beside the dice button. |
| `bottomCenter` | `DrawPanel` (drawings list) |
| `bottomRight` | Zoom controls |
| `overlay` (front layer) | `DiceOverlay`: dice canvas and roll banner. It ignores pointer events except the banner. |

- A region stacks its panels with a gap. Panels never overlap by position. Popovers (dice tray, rail drawers) may cover other regions.
- Do not use `position: absolute` or pixel offsets on a panel. `npm run lint` rejects them.
- Z-index tokens: `--z-panel` for regions, `--z-popover` for the rail and dice regions, `--z-dice` for the overlay, `--z-banner`, `--z-chrome`.
- `--gutter` sets the outer padding and the gap between regions: 18px on desktop, 8px on phones.
- On desktop, `topCenter` spans the first two rows and `rail` spans the left and center columns. Tall tool options do not move the tool bar, and an open DM panel does not widen the left column.
- On phones (600px and less) the header spans the top row. Tool options get the next row. The tool bar is a horizontal row that scrolls sideways, with DM panels above it. The draw panel gets its own row above the dice button and zoom.
- A new table panel goes into a region snippet in the table page. Add a region to `TableLayout` only when no region fits.

## Review

Check at 1280px desktop width and 390px phone width. Confirm clear navigation, readable contrast, useful empty and error states, no horizontal overflow, and correct focus order.
