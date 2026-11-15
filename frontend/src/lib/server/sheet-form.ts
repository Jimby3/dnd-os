export function sheetFromForm(form: FormData) {
	// Browsers post textarea line breaks as CRLF. Store them as LF.
	const clean = (value: unknown) =>
		String(value ?? '')
			.replaceAll('\r\n', '\n')
			.trim();
	const text = (key: string) => clean(form.get(key));
	const number = (key: string) => Number(form.get(key) ?? 0);
	const all = (key: string) => form.getAll(key).map(clean);
	// Rows post parallel name, detail, dice, and modifier fields. Blank rows are dropped.
	const entries = (key: string) => {
		const [names, details, dice, modifiers] = ['name', 'detail', 'dice', 'modifier'].map((f) =>
			all(`${key}.${f}`)
		);
		return names
			.map((name, i) => ({
				name,
				...(details[i] && { detail: details[i] }),
				...(dice[i] && { dice: dice[i] }),
				...(Number(modifiers[i]) && { modifier: Number(modifiers[i]) })
			}))
			.filter((entry) => Object.values(entry).some(Boolean));
	};
	// Number fields named key.subkey become a map. Blank fields are dropped.
	const counts = (key: string) =>
		Object.fromEntries(
			[...form.keys()]
				.filter((name) => name.startsWith(`${key}.`) && text(name))
				.map((name) => [name.slice(key.length + 1), number(name)])
		);
	const skills = Object.fromEntries(
		[...form.keys()]
			.filter((name) => name.startsWith('skill_'))
			.map((name) => [name.slice(6), number(name)])
			.filter(([, rank]) => rank)
	);
	const abilities = Object.fromEntries(
		['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'].map((name) => [
			name,
			number(name)
		])
	);
	const saves = Object.fromEntries(
		['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'].map((name) => [
			name,
			form.has(`save_${name}`)
		])
	);
	return {
		version: 1,
		name: text('name'),
		species: text('species'),
		background: text('background'),
		classes: text('classes'),
		level: number('level'),
		experience: number('experience'),
		alignment: text('alignment'),
		abilities,
		save_proficiencies: saves,
		skill_proficiencies: skills,
		armor_class: number('armor_class'),
		initiative_bonus: number('initiative_bonus'),
		speed: number('speed'),
		hit_point_maximum: number('hit_point_maximum'),
		hit_points: number('hit_points'),
		temporary_hit_points: number('temporary_hit_points'),
		hit_dice: text('hit_dice'),
		death_save_successes: number('death_save_successes'),
		death_save_failures: number('death_save_failures'),
		attacks: entries('attacks'),
		spells: entries('spells'),
		spell_slots: counts('spell_slots'),
		equipment: entries('equipment'),
		features: entries('features'),
		proficiencies: entries('proficiencies'),
		resources: entries('resources'),
		currency: counts('currency'),
		notes: text('notes')
	};
}
