export interface WorldRuntimeInput {
	scheduler: string;
	workerEnabled: boolean;
	paused: boolean;
	spent: number;
	held: number;
	limit: number;
	lastActive: string | null;
	now: number;
}

export interface WorldRuntimeStatus {
	autoTickRunning: boolean;
	tone: 'ok' | 'warn' | 'err' | 'info';
	badge: string;
	headline: string;
	detail: string;
	idleDaysLeft: number;
}

const DAY_MS = 86_400_000;

export function describeWorldRuntime(input: WorldRuntimeInput): WorldRuntimeStatus {
	const parsedActive = input.lastActive ? Date.parse(input.lastActive) : Number.NaN;
	const idleDaysLeft = Number.isFinite(parsedActive)
		? Math.min(14, Math.max(0, 14 - Math.floor((input.now - parsedActive) / DAY_MS)))
		: 14;

	if (!input.workerEnabled) {
		return {
			autoTickRunning: false,
			tone: 'err',
			badge: '자동 처리 꺼짐',
			headline: '자동 처리 꺼짐 · 일상 갱신 정지',
			detail: '서버에서 자동 AI 처리가 꺼져 있어 정기 일상 갱신과 자동 답장이 실행되지 않아요.',
			idleDaysLeft
		};
	}

	if (input.paused) {
		return {
			autoTickRunning: false,
			tone: 'warn',
			badge: '일시중지됨',
			headline: 'AI 실행 일시중지 · 일상 갱신 정지',
			detail: '운영 설정에서 실행이 중지되어 정기 일상 갱신과 수동 갱신이 잠시 멈춰 있어요.',
			idleDaysLeft
		};
	}

	if (input.limit <= 0 || input.spent + input.held >= input.limit) {
		return {
			autoTickRunning: false,
			tone: 'warn',
			badge: '예산 보류',
			headline: '월 예산 한도 도달 · 새 실행 보류',
			detail:
				'이번 달 예산 한도에 도달해 새 일상 갱신과 답장 작성을 보류하고 있어요. 한도 조정 또는 월초 초기화 후 다시 이어져요.',
			idleDaysLeft
		};
	}

	if (input.scheduler === 'awaiting_first_login') {
		return {
			autoTickRunning: false,
			tone: 'info',
			badge: '첫 로그인 대기',
			headline: '첫 로그인 대기 중',
			detail: '첫 사용자가 로그인하기 전까지 자동 일상 갱신을 대기 상태로 유지해요.',
			idleDaysLeft
		};
	}

	if (input.scheduler === 'paused_idle') {
		return {
			autoTickRunning: false,
			tone: 'warn',
			badge: '휴면 정지',
			headline: '14일 무접속 휴면 정지',
			detail:
				'서비스 전체에서 14일간 활동이 없어 일상 갱신이 자동으로 멈췄어요. 다시 접속하면 순서대로 재개돼요.',
			idleDaysLeft: 0
		};
	}

	if (input.scheduler === 'active') {
		if (input.lastActive !== null && idleDaysLeft === 0) {
			return {
				autoTickRunning: false,
				tone: 'warn',
				badge: '휴면 대기',
				headline: '14일 무접속 휴면 전환 대기',
				detail: '서비스 전체에서 14일간 활동이 없어 다음 주기 점검 시 휴면 정지로 전환돼요.',
				idleDaysLeft: 0
			};
		}
		return {
			autoTickRunning: true,
			tone: 'ok',
			badge: '자동 진행 중',
			headline: '일상 자동 갱신 중',
			detail: '활성 펜팔들이 주기적으로 돌아가며 각자의 일상을 새로 쓰고 있어요.',
			idleDaysLeft
		};
	}

	return {
		autoTickRunning: false,
		tone: 'info',
		badge: '상태 확인 필요',
		headline: `일정 상태 확인 필요 (${input.scheduler || '미지정'})`,
		detail: '자동 일정 상태를 확인해 주세요.',
		idleDaysLeft
	};
}
