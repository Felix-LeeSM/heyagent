export type Account = { id: number; admin: boolean };

export type BadgeTone = 'neutral' | 'accent' | 'info' | 'ok' | 'warn' | 'danger' | 'outline';

export type Penpal = {
	id: string;
	name: string;
	handle?: string;
	age?: number;
	gender?: string;
	hometown?: string;
	city: string;
	country?: string;
	hometownNoteNative?: string;
	hometownNote?: string;
	quote?: string;
	zone: string;
	distance: number;
	pace: string;
	language: string;
	status: string;
	traits: string[];
	interests?: string[];
	aboutNative?: string;
	about: string;
	favourite: boolean;
};

export type InboxThread = {
	personaId: string;
	name: string;
	preview: string;
	unread: number;
	state: string;
	city?: string;
	country?: string;
	language?: string;
	zone?: string;
	distance?: number;
	lastAt?: string;
	due?: string | null;
	hasPhoto?: boolean;
};

export type NoteMark = {
	id: string;
	kind?: string;
	paragraph: number;
	sentence: number;
};

export type ThreadLetter = {
	id: string;
	from: string;
	sent: string;
	read: string | null;
	body: string[][];
	photos: string[];
	notes: NoteMark[];
};

export type ThreadDetail = {
	state: string;
	due: string | null;
	letters: ThreadLetter[];
};

export type NoteEntry = {
	id: string;
	persona: string;
	language?: string;
	kind: string;
	original: string;
	context?: string;
	example?: string;
	letterId?: string;
	paragraph?: number;
	sentence?: number;
	suggestion: string;
	alternative: string;
	tone: string;
	explanation: string;
	saved: boolean;
};

export type CreateVocabInput = {
	letterId?: string;
	paragraph?: number;
	sentence?: number;
	language?: 'ja' | 'en';
	text: string;
	suggestion?: string;
	example?: string;
	explanation?: string;
};

export type ProfileData = Record<'display_name' | 'handle' | 'city' | 'bio', string> &
	Record<'japanese_level' | 'english_level', number> & { interests: string[] };

const displayNameKey = 'display_name';
const japaneseLevelKey = 'japanese_level';
const englishLevelKey = 'english_level';

export type NoticeItem = {
	id: string;
	read: boolean;
	kind: string;
	persona: string | null;
	created: string;
};

export type PhotoAsset = {
	src: string;
	srcset: string;
	sizes: string;
	eager: boolean;
};

export function avatarPhoto(personaId: string, sizes: string, eager = true): PhotoAsset {
	const id = encodeURIComponent(personaId);
	return {
		src: `/api/avatars/${id}?size=md`,
		srcset: `/api/avatars/${id}?size=sm 96w, /api/avatars/${id}?size=md 200w, /api/avatars/${id}?size=lg 400w`,
		sizes,
		eager
	};
}

export function letterThumbPhoto(photoId: string): PhotoAsset {
	const id = encodeURIComponent(photoId);
	return {
		src: `/api/photos/${id}?size=thumb`,
		srcset: `/api/photos/${id}?size=sm 240w, /api/photos/${id}?size=thumb 400w`,
		sizes: '240px',
		eager: true
	};
}

export const PROFICIENCY_LEVELS = ['기초', '일상', '모국어'] as const;

export const PRESET_INTERESTS = [
	'필름 사진',
	'독서',
	'산책',
	'요리',
	'전시',
	'음악',
	'카페',
	'여행'
] as const;

export type CityOption = {
	name: string;
	region: string;
	alias: string;
};

export const CITY_CATALOG: readonly CityOption[] = [
	{ name: '서울', region: '대한민국', alias: 'seoul' },
	{ name: '부산', region: '대한민국', alias: 'busan' },
	{ name: '인천', region: '대한민국', alias: 'incheon' },
	{ name: '대구', region: '대한민국', alias: 'daegu' },
	{ name: '제주', region: '대한민국', alias: 'jeju' },
	{ name: '도쿄', region: '일본', alias: 'tokyo' },
	{ name: '오사카', region: '일본', alias: 'osaka' },
	{ name: '교토', region: '일본', alias: 'kyoto' },
	{ name: '런던', region: '영국', alias: 'london' },
	{ name: '뉴욕', region: '미국', alias: 'new york' }
];

export function filterCities(query: string, limit = 8): CityOption[] {
	const q = query.trim().toLowerCase();
	if (!q) {
		return CITY_CATALOG.slice(0, limit);
	}
	return CITY_CATALOG.filter(
		(item) =>
			item.name.toLowerCase().includes(q) ||
			item.region.toLowerCase().includes(q) ||
			item.alias.includes(q)
	).slice(0, limit);
}

export function emptyProfile(): ProfileData {
	return {
		[displayNameKey]: '',
		handle: '',
		city: '',
		bio: '',
		interests: [],
		[japaneseLevelKey]: 1,
		[englishLevelKey]: 1
	};
}

export function normalizeProfile(raw: Partial<ProfileData> | null | undefined): ProfileData {
	if (!raw || typeof raw !== 'object' || (!('handle' in raw) && !('display_name' in raw))) {
		return emptyProfile();
	}
	return {
		[displayNameKey]: raw.display_name ?? '',
		handle: raw.handle ?? '',
		city: raw.city ?? '',
		bio: raw.bio ?? '',
		interests: Array.isArray(raw.interests) ? raw.interests : [],
		[japaneseLevelKey]: raw.japanese_level ?? 1,
		[englishLevelKey]: raw.english_level ?? 1
	};
}

export function languageName(lang?: string): string {
	if (lang === 'ja') {
		return '일본어';
	}
	if (lang === 'en') {
		return '영어';
	}
	return '';
}

export function langAttr(language?: string): 'ja' | 'en' | undefined {
	return language === 'ja' || language === 'en' ? language : undefined;
}

export function langCodeBadge(language?: string): string {
	return language === 'ja' ? 'JA' : language === 'en' ? 'EN' : '';
}

export function proficiencyLabel(level: number): string {
	return PROFICIENCY_LEVELS[Math.max(0, Math.min(2, level - 1))] ?? '기초';
}

export function formatLocalTime(zone: string | undefined, atIso: string): string {
	if (!zone || !atIso) {
		return '';
	}
	const ref = new Date(atIso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: zone,
			hour: '2-digit',
			minute: '2-digit',
			hour12: false
		}).format(ref);
	} catch {
		return '';
	}
}

export function formatTimeDiffFromSeoul(zone: string | undefined, atIso: string): string {
	if (!zone || !atIso) {
		return '';
	}
	const now = new Date(atIso);
	if (Number.isNaN(now.getTime())) {
		return '';
	}
	try {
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

export function formatShortDateTime(iso: string | undefined | null, timeZone?: string): string {
	if (!iso) {
		return '';
	}
	const ref = new Date(iso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			timeZone: timeZone || undefined,
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(ref);
	} catch {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			hour: 'numeric',
			minute: '2-digit'
		}).format(ref);
	}
}

export function formatDayLabel(iso: string): string {
	const ref = new Date(iso);
	if (Number.isNaN(ref.getTime())) {
		return '';
	}
	try {
		return new Intl.DateTimeFormat('ko-KR', {
			month: 'short',
			day: 'numeric',
			weekday: 'short'
		}).format(ref);
	} catch {
		return '';
	}
}

export function formatArrivalLabel(thread: InboxThread): string {
	if (thread.state === 'scheduled' && thread.due) {
		const formatted = formatShortDateTime(thread.due);
		return thread.city ? `${thread.city}에서 오는 중 · ${formatted}` : `${formatted} 도착 예정`;
	}
	if (thread.state === 'sending') {
		return '전달 중';
	}
	if (thread.state === 'delayed') {
		return '답장이 평소보다 조금 늦어지고 있어요';
	}
	if (thread.lastAt) {
		return formatShortDateTime(thread.lastAt);
	}
	return '최근 대화';
}

export function splitParagraphs(text?: string): string[] {
	if (!text) {
		return [];
	}
	return text
		.split(/\n+/)
		.map((part) => part.trim())
		.filter(Boolean);
}

export function filterPoolPeople(people: Penpal[], language: 'all' | 'ja' | 'en'): Penpal[] {
	return people.filter((person) => language === 'all' || person.language === language);
}

export function filterNotifications(items: NoticeItem[], filter: 'all' | 'unread'): NoticeItem[] {
	return filter === 'unread' ? items.filter((item) => !item.read) : items;
}

export function joinSentenceSpace(text: string, language?: string): string {
	if (language === 'ja') {
		return /[〜~…]$/.test(text.trimEnd()) ? ' ' : '';
	}
	return ' ';
}

export const POOL_PAGE_SIZE = 10;

export function paginateItems<T>(
	items: T[],
	page: number,
	pageSize: number
): { items: T[]; page: number; totalPages: number } {
	const size = Math.max(1, pageSize);
	const totalPages = Math.max(1, Math.ceil(items.length / size));
	const current = Math.min(totalPages, Math.max(1, Math.floor(page) || 1));
	const start = (current - 1) * size;
	return { items: items.slice(start, start + size), page: current, totalPages };
}

export function formatCountryCity(country?: string, city?: string): string {
	return [country?.trim(), city?.trim()].filter(Boolean).join(' ');
}

export function cityTimeLine(
	language: string | undefined,
	city: string | undefined,
	zone: string | undefined,
	atIso: string,
	country?: string
): string {
	return [
		languageName(language),
		[formatCountryCity(country, city), formatLocalTime(zone, atIso)].filter(Boolean).join(' ')
	]
		.filter(Boolean)
		.join(' · ');
}

export function formatPartnerLocation(person: Penpal): string {
	const genderLabel = person.gender === 'female' ? '여성' : person.gender === 'male' ? '남성' : '';
	return [
		person.age ? `${person.age}` : '',
		genderLabel,
		[person.city, person.country].filter(Boolean).join(', ')
	]
		.filter(Boolean)
		.join(' · ');
}

export function formatPartnerMeta(
	city: string,
	distance: number,
	zone: string,
	atIso: string,
	country?: string
): string {
	return [
		formatCountryCity(country, city),
		distance ? `${distance.toLocaleString()}km` : '',
		formatLocalTime(zone, atIso)
	]
		.filter(Boolean)
		.join(' · ');
}

export function formatPaceText(pace: string): string {
	if (!pace) {
		return '반나절에서 며칠 뒤에 도착해요.';
	}
	return pace.startsWith('보통 ') ? `${pace} 걸려요.` : `보통 ${pace} 걸려요.`;
}

export function noteKindBadge(kind: string): { label: string; tone: BadgeTone } {
	if (kind === 'correction') {
		return { label: '표현 다듬기', tone: 'accent' };
	}
	if (kind === 'vocab') {
		return { label: '내 단어', tone: 'ok' };
	}
	return { label: '어감 노트', tone: 'info' };
}

export function normalizeManualWord(raw: string): string {
	const trimmed = raw.trim();
	if (!trimmed || /[\r\n\t\0]/.test(trimmed) || Array.from(trimmed).length > 120) {
		return '';
	}
	return trimmed;
}

export function normalizeSelectedWord(raw: string, sentence: string): string {
	const trimmed = normalizeManualWord(raw);
	return trimmed && sentence.includes(trimmed) ? trimmed : '';
}

export function validateProfileInterests(
	interests: string[],
	pending: string
): { nextInterests: string[]; error: string } {
	const next = [...interests];
	if (pending.trim()) {
		if (next.length >= 20) {
			return { nextInterests: next, error: '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.' };
		}
		next.push(pending.trim());
	}
	if (next.length > 20 || next.some((item) => Array.from(item).length > 40)) {
		return { nextInterests: next, error: '관심사는 각각 40자까지, 총 20개까지 넣을 수 있어요.' };
	}
	return { nextInterests: next, error: '' };
}
