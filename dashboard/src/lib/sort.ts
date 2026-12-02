export type SortState<K> = { key: K; desc: boolean };

// clicking the active column flips it; a new column starts descending, text columns ascending
export function toggleSort<K>(s: SortState<K>, key: K, text: boolean): SortState<K> {
	return s.key === key ? { key, desc: !s.desc } : { key, desc: !text };
}

function compare(a: unknown, b: unknown): number {
	if (typeof a === 'string' && typeof b === 'string') return a.localeCompare(b);
	return Number(a) - Number(b);
}

// ties fall back to tieKey ascending
export function sortRows<T>(rows: T[], s: SortState<keyof T>, tieKey: keyof T): T[] {
	return [...rows].sort((a, b) => {
		const diff = compare(a[s.key], b[s.key]);
		if (diff === 0) return compare(a[tieKey], b[tieKey]);
		return s.desc ? -diff : diff;
	});
}
