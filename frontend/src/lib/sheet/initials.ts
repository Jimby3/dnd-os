/** Up to two capital letters from a name, for a crest. */
export const initials = (name: unknown) =>
	String(name ?? '')
		.split(/\s+/)
		.filter(Boolean)
		.slice(0, 2)
		.map((word) => word[0].toUpperCase())
		.join('');
