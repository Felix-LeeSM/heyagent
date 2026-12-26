type Person = {
	catchup?: boolean;
	status: string;
	next: string;
	retry: string | null;
	episodes: { date: string }[];
};
export function dueAt(p: Person, now: number) {
	if (p.retry) {
		return Date.parse(p.retry);
	}
	return p.catchup ? now : Date.parse(p.next);
}
export function slots(p: Person, date: string, stage: string, now = Date.parse(p.next)): string[] {
	const labels = p.episodes.filter((e) => e.date === date).map(() => '완료(현지)');
	if (p.status === 'paused') {
		return labels;
	}
	const start = Date.parse(`${date}T00:00:00Z`);
	const end = start + 86_400_000;
	const due = dueAt(p, now);
	if (start <= due && due < end) {
		labels.push(stage);
	}
	const period = 84 * 3_600_000;
	const base = Date.parse(p.next);
	const first = base + Math.max(0, Math.floor((Math.max(due, now) - base) / period) + 1) * period;
	const after = first + Math.max(0, Math.ceil((start - first) / period)) * period;
	if (after < end) {
		labels.push('예정');
	}
	return labels;
}
