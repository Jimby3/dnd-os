import { describe, expect, it } from 'vitest';
import { sheetFromForm } from './sheet-form';

describe('sheet form', () => {
	it('maps native fields into the API contract', () => {
		const form = new FormData();
		form.set('name', '  Aria  ');
		form.set('level', '5');
		for (const ability of ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'])
			form.set(ability, '12');
		form.set('save_wisdom', 'on');
		form.set('skills', '{"perception":2}');
		form.set('attacks', '[{"name":"Bow","dice":"1d8+2"}]');
		const sheet = sheetFromForm(form);
		expect(sheet.name).toBe('Aria');
		expect(sheet.level).toBe(5);
		expect(sheet.save_proficiencies.wisdom).toBe(true);
		expect(sheet.skill_proficiencies).toEqual({ perception: 2 });
		expect(sheet.attacks).toEqual([{ name: 'Bow', dice: '1d8+2' }]);
		expect(sheet.features).toEqual([]);
	});
	it('rejects invalid section JSON', () => {
		const form = new FormData();
		form.set('skills', 'invalid');
		expect(() => sheetFromForm(form)).toThrow();
	});
});
