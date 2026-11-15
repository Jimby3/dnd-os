<script lang="ts">
	// eslint-disable-next-line @typescript-eslint/no-explicit-any -- sheet JSON fields vary by section and bind to inputs.
	let { sheet }: { sheet: Record<string, any> } = $props();
	const abilityNames = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'];
	const title = (word: string) => word[0].toUpperCase() + word.slice(1);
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
	<div class="grid">
		{#each [['name', 'Character name'], ['species', 'Species'], ['background', 'Background'], ['classes', 'Class and subclass'], ['alignment', 'Alignment']] as [key, label] (key)}
			<label>{label}<input id={key} name={key} value={sheet[key] ?? ''} required={key === 'name'} /></label>
		{/each}
		<label
			>Level<input
				id="level"
				name="level"
				type="number"
				min="1"
				max="20"
				value={sheet.level ?? 1}
				required
			/></label
		>
		<label
			>Experience<input
				id="experience"
				name="experience"
				type="number"
				min="0"
				value={sheet.experience ?? 0}
			/></label
		>
	</div>
</fieldset>
<fieldset>
	<legend>Abilities and saves</legend>
	<div class="grid abilities">
		{#each abilityNames as ability (ability)}
			<div class="ability">
				<label
					>{title(ability)}<input
						id={ability}
						name={ability}
						type="number"
						min="1"
						max="30"
						value={sheet.abilities?.[ability] ?? 10}
						required
					/></label
				>
				<label class="check"
					><input
						id="save_{ability}"
						name="save_{ability}"
						type="checkbox"
						checked={sheet.save_proficiencies?.[ability] ?? false}
					/>Save proficiency<span class="sr-only">, {ability}</span></label
				>
			</div>
		{/each}
	</div>
	<label
		>Skill ranks<small>JSON object, 0 to 2 per skill</small><textarea id="skills" name="skills" rows="5"
			>{JSON.stringify(sheet.skill_proficiencies ?? {}, null, 2)}</textarea
		></label
	>
</fieldset>
<fieldset>
	<legend>Combat</legend>
	<div class="grid">
		{#each [['armor_class', 'Armor class'], ['initiative_bonus', 'Initiative bonus'], ['speed', 'Speed'], ['hit_point_maximum', 'Maximum hit points'], ['hit_points', 'Current hit points'], ['temporary_hit_points', 'Temporary hit points'], ['death_save_successes', 'Death save successes'], ['death_save_failures', 'Death save failures']] as [key, label] (key)}
			<label>{label}<input id={key} name={key} type="number" value={sheet[key] ?? 0} /></label>
		{/each}
		<label>Hit dice<input id="hit_dice" name="hit_dice" value={sheet.hit_dice ?? ''} /></label>
	</div>
</fieldset>
<fieldset>
	<legend>Lists</legend>
	<div class="grid wide">
		{#each sections.slice(1) as [key, label, fallback] (key)}
			<label
				>{label.split(' (')[0]}<small>{label.slice(label.indexOf('(') + 1, -1)}</small><textarea
					id={key}
					name={key}
					rows="5">{JSON.stringify(sheet[key] ?? fallback, null, 2)}</textarea
				></label
			>
		{/each}
	</div>
</fieldset>
<fieldset>
	<legend>Notes</legend>
	<label
		>Notes, backstory, and other details<textarea id="notes" name="notes" rows="8"
			>{sheet.notes ?? ''}</textarea
		></label
	>
</fieldset>

<style>
	fieldset {
		display: grid;
		gap: var(--space-3);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-3);
	}
	.wide {
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 20rem), 1fr));
	}
	.abilities {
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 9rem), 1fr));
	}
	.ability {
		display: grid;
		gap: var(--space-2);
	}
	.check {
		display: flex;
		align-items: center;
		gap: var(--space-2);
		color: var(--ink-muted);
		font-weight: normal;
	}
	small {
		font-size: var(--text-xs);
		font-weight: normal;
	}
	textarea {
		font-variant-numeric: tabular-nums;
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
