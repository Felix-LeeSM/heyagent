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
			badge: '워커 비활성',
			headline: '유료 워커 비활성 · 자동 진행 정지',
			detail: `DB 스케줄러 상태는 "${input.scheduler}"이지만 서버 유료 호출 워커가 꺼져 있어 월드 틱과 자동 답장이 실행되지 않아요.`,
			idleDaysLeft
		};
	}

	if (input.paused) {
		return {
			autoTickRunning: false,
			tone: 'warn',
			badge: '호출 중지',
			headline: '유료 호출 일시중지 · 자동 진행 정지',
			detail: `DB 스케줄러 상태는 "${input.scheduler}"이지만 운영 설정에서 유료 호출이 중지되어 자동 진행과 수동 1회 실행이 멈춰 있어요.`,
			idleDaysLeft
		};
	}

	if (input.limit <= 0 || input.spent + input.held >= input.limit) {
		return {
			autoTickRunning: false,
			tone: 'warn',
			badge: '예산 보류',
			headline: '월 예산 한도 도달 · 예약 보류',
			detail:
				'이번 달 예산 한도에 도달해 새 월드 틱과 답장 호출을 보류하고 있어요. 한도 조정 또는 월초 리셋 후 자동 재개돼요.',
			idleDaysLeft
		};
	}

	if (input.scheduler === 'awaiting_first_login') {
		return {
			autoTickRunning: false,
			tone: 'info',
			badge: '첫 로그인 대기',
			headline: '첫 로그인 대기 중',
			detail: '첫 사용자가 로그인하기 전까지 공용 월드 스케줄러를 대기 상태로 유지해요.',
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
				'서비스 전체에서 14일간 인증된 활동이 없어 월드 틱이 자동 일시정지됐어요. 재접속 시 순차적으로 복귀해요.',
			idleDaysLeft: 0
		};
	}

	if (input.scheduler === 'active') {
		return {
			autoTickRunning: true,
			tone: 'ok',
			badge: '자동 진행 중',
			headline: '월드 자동 진행 중',
			detail: '16인 캐릭터가 84시간 주기 위상 분산 일정에 맞춰 공용 일상을 갱신하고 있어요.',
			idleDaysLeft
		};
	}

	return {
		autoTickRunning: false,
		tone: 'info',
		badge: '상태 확인 필요',
		headline: `일정 대기 (${input.scheduler || '미지정'})`,
		detail: '스케줄러 상태를 확인해 주세요.',
		idleDaysLeft
	};
}
