export type GridFit = { grid: number; offsetX: number; offsetY: number };
export type Box = { left: number; top: number; width: number };

const round = (value: number) => Math.round(value * 100) / 100;
/** Wraps a value into [0, grid). */
export const wrap = (value: number, grid: number) => round(((value % grid) + grid) % grid) % grid;

/** Fits the grid to a box dragged over `cells` printed cells across. Cells stay square. */
export function fitGrid(box: Box, cells: number): GridFit | null {
	if (!(box.width > 0) || !Number.isFinite(box.width) || !Number.isInteger(cells) || cells < 1) return null;
	const grid = round(box.width / cells);
	if (grid <= 0) return null;
	return { grid, offsetX: wrap(box.left, grid), offsetY: wrap(box.top, grid) };
}

/** Moves the offsets by dx and dy pixels. The offsets wrap inside one cell. */
export function nudge(fit: GridFit, dx: number, dy: number): GridFit {
	return { ...fit, offsetX: wrap(fit.offsetX + dx, fit.grid), offsetY: wrap(fit.offsetY + dy, fit.grid) };
}

/** Returns grid line positions along one axis for drawing. */
export function lines(size: number, grid: number, offset: number): number[] {
	if (!(grid > 0)) return [];
	const out: number[] = [];
	for (let at = offset; at <= size; at += grid) out.push(at);
	return out;
}
