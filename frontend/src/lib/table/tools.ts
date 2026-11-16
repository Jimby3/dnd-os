// The table tool bar model. One list serves the bar, the top bar, and the key map.
export type ToolId = 'move' | 'pan' | 'fog' | 'walls' | 'draw' | 'measure' | 'pointer' | 'text';
export type ToolMode = { id: string; label: string };
// A group is one row of exclusive modes, such as Reveal/Hide. Digit keys count across groups.
export type ModeGroup = { id: string; label: string; modes: ToolMode[] };
export type Tool = {
	id: ToolId;
	label: string;
	key: string;
	dmOnly?: boolean;
	// Player permission that gates the tool. Absent means always allowed.
	perm?: string;
	groups?: ModeGroup[];
};
export type Choice = Record<string, string>;

export const tools: Tool[] = [
	{ id: 'move', label: 'Move', key: 'v', perm: 'token.move' },
	{ id: 'pan', label: 'Pan', key: 'h' },
	{
		id: 'fog',
		label: 'Fog',
		key: 'f',
		dmOnly: true,
		groups: [
			{
				id: 'fogMode',
				label: 'Fog action',
				modes: [
					{ id: 'reveal', label: 'Reveal' },
					{ id: 'hide', label: 'Hide' }
				]
			},
			{
				id: 'fogShape',
				label: 'Fog shape',
				modes: [
					{ id: 'rect', label: 'Rect' },
					{ id: 'poly', label: 'Polygon' }
				]
			}
		]
	},
	{ id: 'walls', label: 'Walls', key: 'w', dmOnly: true },
	{
		id: 'draw',
		label: 'Draw',
		key: 'd',
		perm: 'drawing',
		groups: [
			{
				id: 'drawMode',
				label: 'Draw mode',
				modes: [
					{ id: 'brush', label: 'Brush' },
					{ id: 'line', label: 'Line' },
					{ id: 'rect', label: 'Rectangle' },
					{ id: 'circle', label: 'Circle' },
					{ id: 'eraser', label: 'Eraser' }
				]
			}
		]
	},
	{
		id: 'measure',
		label: 'Measure',
		key: 'm',
		perm: 'map.measure',
		groups: [
			{
				id: 'measure',
				label: 'Measure shape',
				modes: [
					{ id: 'line', label: 'Line' },
					{ id: 'range', label: 'Range' }
				]
			}
		]
	},
	{ id: 'pointer', label: 'Pointer', key: 'q', perm: 'map.pointer' },
	{ id: 'text', label: 'Text', key: 't', perm: 'drawing' }
];

export const defaultChoice = (): Choice => ({
	fogMode: 'reveal',
	fogShape: 'rect',
	measure: 'line',
	// 'on' keeps a measurement on the map after the drag ends.
	measureKeep: 'off',
	drawMode: 'brush',
	pointerShow: 'on',
	// 'on' makes a DM ping pan every player view.
	pointerFocus: 'off'
});

export const visibleTools = (role: string) => tools.filter((t) => !t.dmOnly || role === 'dm');

export const toolEnabled = (tool: Tool, role: string, perms: Record<string, boolean>) =>
	role === 'dm' || !tool.perm || perms[tool.perm] !== false;

export const keyToTool = (key: string, role: string) =>
	visibleTools(role).find((t) => t.key === key.toLowerCase());

// Digit 1-9 picks the nth mode across the tool's groups, in top bar order.
export function keyToMode(tool: Tool, digit: string): { group: string; mode: string } | undefined {
	const n = Number(digit) - 1;
	if (!(n >= 0)) return;
	const flat = (tool.groups ?? []).flatMap((g) => g.modes.map((m) => ({ group: g.id, mode: m.id })));
	return flat[n];
}
