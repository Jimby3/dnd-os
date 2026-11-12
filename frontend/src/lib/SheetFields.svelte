<script lang="ts">
	// eslint-disable-next-line @typescript-eslint/no-explicit-any -- sheet JSON fields vary by section and bind to inputs.
	let { sheet }: { sheet: Record<string, any> } = $props();
	const abilityNames = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'];
	const sections = [
		['skills', 'Skill ranks (JSON object, 0 to 2)', {}],
		['attacks', 'Attacks (JSON list of name, detail, dice, modifier)', []],
		['spells', 'Spells (JSON list of name, detail, dice, modifier)', []],
		['spell_slots', 'Spell slots (JSON object)', {}],
		['equipment', 'Equipment (JSON list of name and detail)', []],
		['features', 'Features (JSON list of name and detail)', []],
		['proficiencies', 'Proficiencies (JSON list of name and detail)', []],
		['resources', 'Resources (JSON list of name and detail)', []],
		['currency', 'Currency (JSON object)', {}]
	] as const;
</script>

<fieldset>
	<legend>Identity</legend>
	{#each [['name', 'Character name'], ['species', 'Species'], ['background', 'Background'], ['classes', 'Class and subclass'], ['alignment', 'Alignment']] as [key, label] (key)}
		<label for={key}>{label}</label><input
			id={key}
			name={key}
			value={sheet[key] ?? ''}
			required={key === 'name'}
		/>
	{/each}
	<label for="level">Level</label><input
		id="level"
		name="level"
		type="number"
		min="1"
		max="20"
		value={sheet.level ?? 1}
		required
	/>
	<label for="experience">Experience</label><input
		id="experience"
		name="experience"
		type="number"
		min="0"
		value={sheet.experience ?? 0}
	/>
</fieldset>
<fieldset>
	<legend>Abilities and saves</legend>
	{#each abilityNames as ability (ability)}
		<label for={ability}>{ability}</label><input
			id={ability}
			name={ability}
			type="number"
			min="1"
			max="30"
			value={sheet.abilities?.[ability] ?? 10}
			required
		/>
		<label for="save_{ability}"
			><input
				id="save_{ability}"
				name="save_{ability}"
				type="checkbox"
				checked={sheet.save_proficiencies?.[ability] ?? false}
			/>
			{ability} save proficiency</label
		>
	{/each}
	<label for="skills">Skill ranks</label><textarea id="skills" name="skills" rows="5"
		>{JSON.stringify(sheet.skill_proficiencies ?? {}, null, 2)}</textarea
	>
</fieldset>
<fieldset>
	<legend>Combat</legend>
	{#each [['armor_class', 'Armor class'], ['initiative_bonus', 'Initiative bonus'], ['speed', 'Speed'], ['hit_point_maximum', 'Maximum hit points'], ['hit_points', 'Current hit points'], ['temporary_hit_points', 'Temporary hit points'], ['death_save_successes', 'Death save successes'], ['death_save_failures', 'Death save failures']] as [key, label] (key)}
		<label for={key}>{label}</label><input id={key} name={key} type="number" value={sheet[key] ?? 0} />
	{/each}
	<label for="hit_dice">Hit dice</label><input id="hit_dice" name="hit_dice" value={sheet.hit_dice ?? ''} />
</fieldset>
{#each sections.slice(1) as [key, label, fallback] (key)}
	<fieldset>
		<legend>{label}</legend><label for={key}>{label}</label><textarea id={key} name={key} rows="5"
			>{JSON.stringify(sheet[key] ?? fallback, null, 2)}</textarea
		>
	</fieldset>
{/each}
<fieldset>
	<legend>Notes</legend><label for="notes">Notes, backstory, and other details</label><textarea
		id="notes"
		name="notes"
		rows="8">{sheet.notes ?? ''}</textarea
	>
</fieldset>
