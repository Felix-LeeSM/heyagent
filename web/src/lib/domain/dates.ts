export function parseIsoParts(iso: string): [number, number, number] {
	const parts = String(iso).split('-');
	return [
		Number.parseInt(parts[0] ?? '2026', 10),
		Number.parseInt(parts[1] ?? '1', 10),
		Number.parseInt(parts[2] ?? '1', 10)
	];
}

export function formatIsoParts(year: number, month: number, day: number): string {
	return `${year}-${String(month).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
}

export function addDaysIso(iso: string, delta: number): string {
	const [y, m, d] = parseIsoParts(iso);
	const dt = new Date(Date.UTC(y, m - 1, d + delta));
	return formatIsoParts(dt.getUTCFullYear(), dt.getUTCMonth() + 1, dt.getUTCDate());
}

export function diffDaysIso(fromIso: string, toIso: string): number {
	const [y1, m1, d1] = parseIsoParts(fromIso);
	const [y2, m2, d2] = parseIsoParts(toIso);
	return Math.round((Date.UTC(y2, m2 - 1, d2) - Date.UTC(y1, m1 - 1, d1)) / 86_400_000);
}

export function isoWeekdayIdx(iso: string): number {
	const [y, m, d] = parseIsoParts(iso);
	const dow = new Date(Date.UTC(y, m - 1, d)).getUTCDay();
	return dow === 0 ? 6 : dow - 1;
}

export function mondayOfIso(iso: string): string {
	return addDaysIso(iso, -isoWeekdayIdx(iso));
}
