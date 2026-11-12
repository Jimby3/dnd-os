// Fails when a component has raw colors, raw z-index values, or pixel-offset panels.
import { readFileSync, readdirSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';

const root = new URL('..', import.meta.url).pathname;
const rules = {
	'raw-color': /#[0-9a-fA-F]{3,8}\b|rgba?\(\s*\d|:\s*(?:white|black)\b/g,
	'raw-z-index': /z-index:\s*-?\d/g,
	'pixel-offset': /(?<![-\w])(?:top|right|bottom|left):\s*-?\d+(?:\.\d+)?(?:px|rem)/g
};

function files(dir) {
	return readdirSync(dir).flatMap((n) => {
		const p = join(dir, n);
		return statSync(p).isDirectory() ? files(p) : p.endsWith('.svelte') ? [p] : [];
	});
}

const counts = {};
for (const f of files(join(root, 'src'))) {
	const style = [...readFileSync(f, 'utf8').matchAll(/<style[^>]*>([\s\S]*?)<\/style>/g)].map((m) => m[1]).join('\n');
	for (const [rule, re] of Object.entries(rules)) {
		const n = style.match(re)?.length ?? 0;
		if (n) (counts[relative(root, f)] ??= {})[rule] = n;
	}
}

const errors = [];
for (const [f, byRule] of Object.entries(counts))
	for (const [rule, n] of Object.entries(byRule))
		errors.push(`${f}: ${rule} ${n}. Use a token from app.css.`);
if (errors.length) {
	console.error(errors.join('\n'));
	process.exit(1);
}
console.log('style check passed');
