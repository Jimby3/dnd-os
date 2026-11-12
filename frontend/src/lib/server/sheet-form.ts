export function sheetFromForm(form: FormData) {
	const text = (key: string) => String(form.get(key) ?? '').trim();
	const number = (key: string) => Number(form.get(key) ?? 0);
	const parse = (key: string, fallback: unknown) => JSON.parse(text(key) || JSON.stringify(fallback));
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
		skill_proficiencies: parse('skills', {}),
		armor_class: number('armor_class'),
		initiative_bonus: number('initiative_bonus'),
		speed: number('speed'),
		hit_point_maximum: number('hit_point_maximum'),
		hit_points: number('hit_points'),
		temporary_hit_points: number('temporary_hit_points'),
		hit_dice: text('hit_dice'),
		death_save_successes: number('death_save_successes'),
		death_save_failures: number('death_save_failures'),
		attacks: parse('attacks', []),
		spells: parse('spells', []),
		spell_slots: parse('spell_slots', {}),
		equipment: parse('equipment', []),
		features: parse('features', []),
		proficiencies: parse('proficiencies', []),
		resources: parse('resources', []),
		currency: parse('currency', {}),
		notes: text('notes')
	};
}
