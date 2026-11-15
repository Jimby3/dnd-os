<script lang="ts">
	import EntryList from '#lib/EntryList.svelte';
	// eslint-disable-next-line @typescript-eslint/no-explicit-any -- sheet JSON fields vary by section and bind to inputs.
	let { sheet }: { sheet: Record<string, any> } = $props();
	const abilityNames = ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'];
	const title = (word: string) => word[0].toUpperCase() + word.slice(1).replaceAll('_', ' ');
	const skills = {
		acrobatics: 'dexterity',
		animal_handling: 'wisdom',
		arcana: 'intelligence',
		athletics: 'strength',
		deception: 'charisma',
		history: 'intelligence',
		insight: 'wisdom',
		intimidation: 'charisma',
		investigation: 'intelligence',
		medicine: 'wisdom',
		nature: 'intelligence',
		perception: 'wisdom',
		performance: 'charisma',
		persuasion: 'charisma',
		religion: 'intelligence',
		sleight_of_hand: 'dexterity',
		stealth: 'dexterity',
		survival: 'wisdom'
	};
	const slotLevels = ['1', '2', '3', '4', '5', '6', '7', '8', '9'].map((n) => [n, `Level ${n}`]);
	const coins = [
		['cp', 'Copper'],
		['sp', 'Silver'],
		['ep', 'Electrum'],
		['gp', 'Gold'],
		['pp', 'Platinum']
	];
	// Known keys first, then any other keys an import or an older sheet saved.
	const withExtra = (known: string[][], values: Record<string, number> = {}) => [
		...known,
		...Object.keys(values)
			.filter((key) => !known.some(([k]) => k === key))
			.map((key) => [key, title(key)])
	];
</script>

<div class="sheet">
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
	</fieldset>
	<fieldset>
		<legend>Skills</legend>
		<div class="skills">
			{#each Object.entries(skills) as [skill, ability] (skill)}
				<label class="skill"
					><span>{title(skill)} <small>{title(ability.slice(0, 3))}</small></span><select
						name="skill_{skill}"
						value={String(sheet.skill_proficiencies?.[skill] ?? 0)}
						><option value="0">Not proficient</option><option value="1">Proficient</option><option value="2"
							>Expertise</option
						></select
					></label
				>
			{/each}
		</div>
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
	{#snippet counts(prefix: string, label: string, fields: string[][], values: Record<string, number> = {})}
		<fieldset>
			<legend>{label}</legend>
			<div class="grid counts">
				{#each fields as [key, text] (key)}
					<label
						>{text}<input
							name="{prefix}.{key}"
							type="number"
							min="0"
							inputmode="numeric"
							value={values[key] ?? ''}
						/></label
					>
				{/each}
			</div>
		</fieldset>
	{/snippet}
	<EntryList name="attacks" label="Attacks" item="attack" entries={sheet.attacks} combat />
	<EntryList name="spells" label="Spells" item="spell" entries={sheet.spells} combat />
	{@render counts('spell_slots', 'Spell slots', withExtra(slotLevels, sheet.spell_slots), sheet.spell_slots)}
	<EntryList name="equipment" label="Equipment" item="item" entries={sheet.equipment} />
	{@render counts('currency', 'Currency', withExtra(coins, sheet.currency), sheet.currency)}
	<EntryList name="features" label="Features" item="feature" entries={sheet.features} />
	<EntryList name="proficiencies" label="Proficiencies" item="proficiency" entries={sheet.proficiencies} />
	<EntryList name="resources" label="Resources" item="resource" entries={sheet.resources} />
	<fieldset>
		<legend>Notes</legend>
		<label
			>Notes, backstory, and other details<textarea id="notes" name="notes" rows="8"
				>{sheet.notes ?? ''}</textarea
			></label
		>
	</fieldset>
</div>

<style>
	/* Sections are separated by space and a heading, not by boxes. */
	.sheet {
		display: grid;
		gap: var(--space-5);
	}
	.sheet :global(fieldset) {
		display: grid;
		gap: var(--space-3);
		border: 0;
		padding: 0;
	}
	.sheet :global(legend) {
		margin-bottom: var(--space-3);
		padding: 0;
		color: var(--ink);
		font-size: var(--text-lg);
		font-weight: var(--weight-medium);
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 12rem), 1fr));
		gap: var(--space-3);
	}
	.counts {
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 6rem), 1fr));
	}
	.skills {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(min(100%, 18rem), 1fr));
		gap: var(--space-2) var(--space-5);
	}
	.skill {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: var(--space-3);
		font-weight: normal;
	}
	.skill select {
		width: 10rem;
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
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		overflow: hidden;
		clip-path: inset(50%);
		white-space: nowrap;
	}
</style>
