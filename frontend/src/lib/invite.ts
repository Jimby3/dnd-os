/** Returns the invite token from a pasted invite URL or bare token, or null. */
export function inviteToken(input: string) {
	const value = input.trim();
	const token = value.match(/\/invite\/([^/?#\s]+)/)?.[1] ?? value;
	return /^[A-Za-z0-9_-]+$/.test(token) ? token : null;
}
