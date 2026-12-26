export type Penpal = {
	id: string;
	name: string;
	handle?: string;
	age?: number;
	gender?: string;
	hometown?: string;
	city: string;
	country?: string;
	hometownNote?: string;
	quote?: string;
	zone: string;
	distance: number;
	pace: string;
	language: string;
	status: string;
	traits: string[];
	interests?: string[];
	about: string;
	favourite: boolean;
};

export const ALL_TRAITS = [
	'이모지 적음',
	'담백함',
	'장난기',
	'플러팅 가능',
	'답장 며칠',
	'반말'
] as const;

export function formatLocalTime(zone?: string): string {
	if (!zone) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: zone,
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).format(new Date());
	} catch {
		return '';
	}
}

export function formatTimeDiffFromSeoul(zone?: string, atIso?: string): string {
	if (!zone) {
		return '';
	}
	try {
		const ref = atIso ? new Date(atIso) : new Date();
		const now = Number.isNaN(ref.getTime()) ? new Date() : ref;
		const asOffset = (tz: string): number => {
			const parts = new Intl.DateTimeFormat('en-US', {
				timeZone: tz,
				year: 'numeric',
				month: '2-digit',
				day: '2-digit',
				hour: '2-digit',
				minute: '2-digit',
				hour12: false
			}).formatToParts(now);
			const get = (type: string) => Number(parts.find((p) => p.type === type)?.value ?? 0);
			const hour = get('hour') === 24 ? 0 : get('hour');
			return Date.UTC(get('year'), get('month') - 1, get('day'), hour, get('minute'));
		};
		const diffHours = Math.round((asOffset(zone) - asOffset('Asia/Seoul')) / 3_600_000);
		if (diffHours === 0) {
			return '시차 없음';
		}
		return diffHours > 0 ? `+${diffHours}시간` : `${diffHours}시간`;
	} catch {
		return '';
	}
}
