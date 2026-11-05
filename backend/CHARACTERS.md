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

Create accepts `{"owner_account_id":"optional UUID","campaign_id":"optional UUID or null","rules_version":2024,"data":{...}}`. A DM must specify an existing player member and a campaign when creating for another account. Update accepts `revision`, `rules_version`, and `data`. Assign accepts `revision` and `campaign_id`. Archive and restore accept `revision`. Create and update return the sheet, including derived `modifiers`.

The sheet has `version: 1`, `name`, `level`, and six required ability scores. Other fields cover identity, saves, skills, combat, attacks, spells, slots, equipment, features, proficiencies, resources, currency, and notes. `rules_version` is 2014 or 2024. Skill ranks are 0, 1, or 2. Attack and spell entries can store `dice` such as `1d8+3` for task 351. The API calculates ability, save, and skill modifiers from scores, level, and proficiency ranks. Other effects remain editable values.

Owners can read and edit their sheets. Campaign members can read assigned sheets. Campaign DMs can edit assigned sheets. Only owners can restore archived sheets. Archived sheets have no campaign. Each account can assign only one active sheet to each campaign. The API returns 400 for invalid data, 401 for missing login, 403 for forbidden actions, 404 for hidden or missing sheets, and 409 for stale revisions or an occupied campaign slot.

## PDF import

Open the character sheet on D&D Beyond. Select **Manage** beside the character name, then **Export to PDF**. [D&D Beyond's export announcement](https://www.dndbeyond.com/forums/d-d-beyond-general/news-announcements/5700-beta-update-august-4th-pdf-export-and-custom) names the character menu and the builder's **What's Next** page as export paths.

Send a multipart `file` field to the preview route. The API reads page `/Annots` widgets, including PDFs without a root `/AcroForm`. It maps identity, abilities, save and skill proficiencies, combat values, attacks, spells, slots, equipment, features, currency, and notes. The preview reports mapped and unmapped field counts and warnings. Correct the values in the form, then create a local sheet. The server discards the upload after preview. It does not import into an existing sheet.

The importer accepts PDFs up to 10 MB, 12 pages, and 3,000 widgets. D&D Beyond can omit details or change widget names. Unmapped values require manual entry. D&D Beyond has no supported public character API, so the app does not call its internal endpoint.
