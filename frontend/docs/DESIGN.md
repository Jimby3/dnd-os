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

The table uses the dark ink surface. DM tools sit in a left rail. The rail
opens map, token, and fog controls beside it on desktop and below it on phones.
Players do not see the DM rail. Everyone gets zoom and fit controls at the
lower right. Keep the canvas interactive area full-screen and preserve its
screen-reader token list and map-rendered status.

The initiative tracker sits on the right in a parchment panel. Its native
details summary shows the round and active combatant. Rows expand for combat
controls, conditions, and token links. Players see their own editable entries
when the campaign grants the `combat` permission. The active token has a gold
ring, and a hovered tracker row highlights its linked token in green.

A round gold dice button sits at the bottom left. It opens a dice tray
above it. Click a die icon to add it to the pool. Right-click removes one.
The tray has a modifier box, Reset, and Roll. Advantage shows only for a
single d20. The DM can roll to "Me" or "Everyone". Clear dice removes the 3D
dice from the table. Dice roll in
a full-screen canvas with pointer events off. The canvas fades after a few
seconds, and `prefers-reduced-motion` skips it. The dock shows a live result
only after the dice rest. Kept dice are highlighted and dropped dice are dimmed.
Keep the bottom right for the zoom cluster and the top right for initiative.

## Table layout

Target state (task 385). Until it lands, do not add new panels with ad hoc positions.

- The table page owns placement. It defines regions: top-left, top-center, top-right, left rail, bottom-left, bottom-center, and bottom-right. Each panel renders into one region.
- Each region holds one panel, or stacks its panels with a gap. Two panels never share a corner by overlap.
- Use one z-index scale from `app.css`: map, panels, popovers, dice canvas, banner, modal.
- Gutters come from tokens: 18px on desktop, 8px on phones.
- Dice: the dice button is in bottom-left. The roll banner is in top-center. Zoom is in bottom-right. Initiative and chat share top-right as a stack or as tabs.

## Review

Check at 1280px desktop width and 390px phone width. Confirm clear navigation, readable contrast, useful empty and error states, no horizontal overflow, and correct focus order.
