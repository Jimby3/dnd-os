import { describe, expect, it } from 'vitest';
import { sheetFromForm } from './sheet-form';

describe('sheet form', () => {
	it('maps native fields into the API contract', () => {
		const form = new FormData();
		form.set('name', '  Aria  ');
		form.set('notes', 'One\r\nTwo');
		form.set('level', '5');
		for (const ability of ['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'])
			form.set(ability, '12');
		form.set('save_wisdom', 'on');
		form.set('skill_perception', '2');
		form.set('skill_stealth', '0');
		for (const [name, detail, dice, modifier] of [
			['Bow', '', '1d8+2', '5'],
			['', '', '', ''],
			['Dagger', 'Thrown', '', '']
		]) {
			form.append('attacks.name', name);
			form.append('attacks.detail', detail);
			form.append('attacks.dice', dice);
			form.append('attacks.modifier', modifier);
		}
		form.set('spell_slots.1', '4');
		form.set('spell_slots.2', '');
		form.set('currency.gp', '15');
		form.set('currency.cp', '0');
		const sheet = sheetFromForm(form);
		expect(sheet.name).toBe('Aria');
		expect(sheet.level).toBe(5);
		expect(sheet.notes).toBe('One\nTwo');
		expect(sheet.save_proficiencies.wisdom).toBe(true);
		expect(sheet.skill_proficiencies).toEqual({ perception: 2 });
		expect(sheet.attacks).toEqual([
			{ name: 'Bow', dice: '1d8+2', modifier: 5 },
			{ name: 'Dagger', detail: 'Thrown' }
		]);
		expect(sheet.spell_slots).toEqual({ '1': 4 });
		expect(sheet.currency).toEqual({ gp: 15, cp: 0 });
		expect(sheet.features).toEqual([]);
	});
});
