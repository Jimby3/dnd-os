export type Kind = 4 | 6 | 8 | 10 | 12 | 20;
export const KINDS: readonly number[] = [4, 6, 8, 10, 12, 20];
export const isPhysical = (sides: number) => sides === 100 || KINDS.includes(sides);
/** Physics bodies for one logical die. A d100 is two d10s (tens, units). */
export const bodyKinds = (sides: number): Kind[] => (sides === 100 ? [10, 10] : isPhysical(sides) ? [sides as Kind] : []);
