import { describe, expect, it } from 'vitest';
import { keyToMode, keyToTool, tools, toolEnabled, visibleTools } from './tools';

const tool = (id: string) => tools.find((t) => t.id === id)!;

describe('tools', () => {
	it('hides DM tools from players', () => {
		expect(visibleTools('player').map((t) => t.id)).not.toContain('fog');
		expect(visibleTools('player').map((t) => t.id)).not.toContain('walls');
		expect(visibleTools('dm').map((t) => t.id)).toContain('walls');
	});
	it('disables a tool when its perm is off for a player only', () => {
		expect(toolEnabled(tool('measure'), 'player', { 'map.measure': false })).toBe(false);
		expect(toolEnabled(tool('measure'), 'player', {})).toBe(true);
		expect(toolEnabled(tool('measure'), 'dm', { 'map.measure': false })).toBe(true);
		expect(toolEnabled(tool('draw'), 'player', {})).toBe(true);
		expect(toolEnabled(tool('draw'), 'player', { drawing: false })).toBe(false);
		expect(toolEnabled(tool('text'), 'player', { drawing: false })).toBe(false);
	});
	it('maps letter keys by role', () => {
		expect(keyToTool('F', 'dm')?.id).toBe('fog');
		expect(keyToTool('f', 'player')).toBeUndefined();
		expect(keyToTool('h', 'dm')?.id).toBe('pan');
		expect(keyToTool('q', 'player')?.id).toBe('pointer');
	});
	it('maps digits to modes across groups', () => {
		expect(keyToMode(tool('fog'), '2')).toEqual({ group: 'fogMode', mode: 'hide' });
		expect(keyToMode(tool('fog'), '4')).toEqual({ group: 'fogShape', mode: 'poly' });
		expect(keyToMode(tool('fog'), '5')).toBeUndefined();
		expect(keyToMode(tool('measure'), '2')).toEqual({ group: 'measure', mode: 'range' });
		expect(keyToMode(tool('draw'), '5')).toEqual({ group: 'drawMode', mode: 'eraser' });
	});
});
