export function resizeLabelPosition(
	handle: { x: number; y: number },
	label: { width: number; height: number },
	canvas: { width: number; height: number },
	bottomLimit: number
): { x: number; y: number } {
	const gap = 14;
	return {
		x: Math.max(gap, Math.min(handle.x - gap - label.width, canvas.width - gap - label.width)),
		y: Math.max(
			gap,
			Math.min(handle.y - gap - label.height, Math.min(canvas.height, bottomLimit) - gap - label.height)
		)
	};
}
