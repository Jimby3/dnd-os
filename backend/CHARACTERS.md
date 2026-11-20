# Character sheet API

All routes require `Authorization: Bearer <session token>`. The SvelteKit server forwards its session cookie. JSON requests and responses use `application/json`.

| Method | Route | Action |
|---|---|---|
| GET | `/api/characters?archived=true&campaign=<id>` | List visible sheets. The archived flag includes the owner's archived sheets. |
| POST | `/api/characters` | Create a sheet. |
| GET | `/api/characters/{id}` | Read a visible sheet. |
| PUT | `/api/characters/{id}` | Update sheet data and rules version. |
| POST | `/api/characters/{id}/assign` | Assign or unassign a sheet. |
| POST | `/api/characters/{id}/archive` | Archive and unassign a sheet. |
| POST | `/api/characters/{id}/restore` | Restore an archived sheet. |
| POST | `/api/characters/import/preview` | Preview a PDF upload. |
| GET | `/api/characters/{id}/rolls` | List the rolls the saved sheet offers. |
| POST | `/api/characters/{id}/rolls` | Roll one saved sheet field. |

Create accepts `{"owner_account_id":"optional UUID","campaign_id":"optional UUID or null","rules_version":2024,"data":{...}}`. A DM must specify an existing player member and a campaign when creating for another account. Update accepts `revision`, `rules_version`, and `data`. Assign accepts `revision` and `campaign_id`. Archive and restore accept `revision`. Create and update return the sheet, including derived `modifiers`.

The sheet has `version: 1`, `name`, `level`, and six required ability scores. Other fields cover identity, saves, skills, combat, attacks, spells, slots, equipment, features, proficiencies, resources, currency, and notes. `rules_version` is 2014 or 2024. Skill ranks are 0, 1, or 2. Entries can store `dice` such as `1d8+3`. New and changed formulas must stay inside the board limits (1 to 20 dice, modifier -100 to 100). An edit keeps an older formula outside the limits, up to its previous count in that list. The API calculates ability, save, and skill modifiers from scores, level, and proficiency ranks. Other effects remain editable values.

Owners can read and edit their sheets. Campaign members can read assigned sheets. Campaign DMs can edit assigned sheets. Only owners can restore archived sheets. Archived sheets have no campaign. Each account can assign only one active sheet to each campaign. The API returns 400 for invalid data, 401 for missing login, 403 for forbidden actions, 404 for hidden or missing sheets, and 409 for stale revisions or an occupied campaign slot.

## Sheet rolls

The server builds every roll from the saved sheet. The client never sends an expression, a modifier, or a total.

`GET /api/characters/{id}/rolls` returns `{revision,campaign_id,actions,private_rolls}`. `private_rolls` is true for a DM of the assigned campaign. Each action has `selector`, `label`, `expression`, `modifiers` (`[{label,value}]`), `modes`, and optional `unavailable` (the reason it cannot roll). The `hit_dice` action has `hit_dice`, the available counts by die size, such as `{"8":2,"10":1}`. The `death_save` action has `state` `"stable"` or `"dead"` when it stops.

| Selector | Roll |
|---|---|
| `ability/<key>` | 1d20 plus the ability modifier. |
| `save/<key>` | 1d20 plus the ability modifier, plus `Proficiency` when proficient. |
| `skill/<key>` | 1d20 plus the governing ability modifier, plus `Proficiency` at rank 1 or `Expertise` (twice proficiency) at rank 2. |
| `initiative` | 1d20 plus the nonzero initiative bonus, else the Dexterity modifier. It changes no combat entry. |
| `attacks/<i>/attack` | 1d20 plus the entry modifier, also when it is 0. |
| `spells/<i>/attack` | 1d20 plus the entry modifier, only when it is not 0. |
| `<list>/<i>/dice` | The entry's `dice` for `attacks`, `spells`, `equipment`, `features`, `proficiencies`, and `resources`. Its constant is the `Bonus` modifier. |
| `hit_dice` | The selected Hit Dice. Each die heals `max(0, face + Constitution modifier)`. |
| `death_save` | 1d20 at 0 HP while both counters are below 3. |

Indices are zero-based and belong to the sheet `revision`. d20 checks, saves, attacks, initiative, and death saves accept `mode` `""`, `"adv"`, or `"dis"`. Stored expressions and Hit Dice accept only `""`.

`POST /api/characters/{id}/rolls` accepts only `{revision,campaign_id,selector,hit_dice?,mode,hidden,faces,throws?}`. `campaign_id` is the sheet's current campaign or null. `hit_dice` holds counts by die size and goes only with the `hit_dice` selector. `faces` and `throws` come from the physics roller for the action's expression, as in `dice.roll`. Any other field returns 400.

The response is `{roll,sheet}`. `roll` is a dice roll with `sheet_details` `{sheet_id,character_name,selector,label,modifiers,health?}`. `sheet` is `{revision,hit_points,hit_dice,death_save_successes,death_save_failures}` after the roll. A Hit Dice roll stores raw faces. Its `total` is the healing after the per-die floor. `health` has `contributions`, `healing_rolled`, `hp_before`, `hp_after`, `hp_gained`, and the remaining `hit_dice`. A death save `health` has the counters and `outcome`: `success`, `failure`, `revived` (natural 20, 1 HP, counters cleared), `stable`, or `dead`. A natural 1 adds two failures. HP never goes above the maximum. A manual edit from 0 HP to more clears both counters.

Who can roll:

- An assigned sheet: its owner and the campaign DMs, while they are members. Players need the campaign's `dice.roll` capability. DMs bypass it. Only DMs may send `hidden:true`.
- An unassigned sheet: only its owner. The roll returns only to the roller. It has no `id` and no campaign record. `hidden` returns 400.
- An archived sheet: nobody (403).

One transaction locks the sheet, resolves the field again, checks access, applies any health change, and saves an assigned roll to campaign history. Only Hit Dice and death saves increase `revision`. The server commits an assigned roll inside the campaign room and then broadcasts it once as `dice.roll`. A hidden roll goes to DMs, and players get `dice.secret`. A failed request changes no health and sends no room event.

Errors: 400 for unknown fields, an unknown or unavailable selector, a bad mode, bad Hit Dice counts, or bad faces. 401 without login. 403 for a denied roll. 404 for a sheet the actor cannot see. 409 when `revision` or `campaign_id` is stale.

Example. A level 5 sheet has Dexterity 16 and Stealth rank 2. The catalog offers `{"selector":"skill/stealth","label":"Stealth","expression":"1d20+9","modifiers":[{"label":"Dexterity","value":3},{"label":"Expertise","value":6}],"modes":["","adv","dis"]}`. The client rolls 2d20 with advantage and lands 4 and 15. It sends `{"revision":7,"campaign_id":"<id>","selector":"skill/stealth","mode":"adv","hidden":false,"faces":[4,15]}`. The server returns and broadcasts expression `2d20kh1+9`, `kept_index` 1, and `total` 24.

## PDF import

Open the character sheet on D&D Beyond. Select **Manage** beside the character name, then **Export to PDF**. [D&D Beyond's export announcement](https://www.dndbeyond.com/forums/d-d-beyond-general/news-announcements/5700-beta-update-august-4th-pdf-export-and-custom) names the character menu and the builder's **What's Next** page as export paths.

Send a multipart `file` field to the preview route. The API reads page `/Annots` widgets, including PDFs without a root `/AcroForm`. It maps identity, abilities, save and skill proficiencies, combat values, attacks, spells, slots, equipment, features, currency, and notes. The preview reports mapped and unmapped field counts and warnings. Correct the values in the form, then create a local sheet. The server discards the upload after preview. It does not import into an existing sheet.

The importer accepts PDFs up to 10 MB, 12 pages, and 3,000 widgets. D&D Beyond can omit details or change widget names. Unmapped values require manual entry. D&D Beyond has no supported public character API, so the app does not call its internal endpoint.
