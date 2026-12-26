type Person = { status: string; next: string; retry: string | null; episodes: { date: string }[] };
export function slots(p: Person, date: string, stage: string): string[] {
	const labels = p.episodes.filter((e) => e.date === date).map(() => '완료(현지)');
	if (p.status === 'paused') {
		return labels;
	}
	const start = Date.parse(`${date}T00:00:00Z`);
	const end = start + 86_400_000;
	const due = Date.parse(p.retry || p.next);
	if (start <= due && due < end) {
		labels.push(stage);
	}
	const period = 84 * 3_600_000;
	const base = Date.parse(p.next);
	const after = base + Math.max(1, Math.floor((due - base) / period) + 1) * period;
	if (after >= start && after < end) {
		labels.push('예정');
	}
	return labels;
}
