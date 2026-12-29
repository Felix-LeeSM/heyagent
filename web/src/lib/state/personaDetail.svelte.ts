import {
	type AdminCall,
	type AdminPersonaDetail,
	type AdminReport,
	callsInMonth,
	type DryRunResult,
	type PersonaOverridePatch,
	projectBudgetGauge,
	type SeasonDigest,
	tickFailureReasonLabel,
	type WorldAnchors,
	type WorldPerson
} from '#lib/domain/operator.ts';
import { type ApiClient, ApiError, apiClient } from '#lib/platform/apiClient.ts';

export type PersonaDetailDeps = {
	client: ApiClient;
	notify: (message: string) => void;
};

export function createPersonaDetailState(deps: Partial<PersonaDetailDeps> = {}) {
	const client = deps.client ?? apiClient;
	const notify = deps.notify ?? (() => undefined);

	let report = $state<AdminReport | null>(null);
	let calls = $state<AdminCall[]>([]);
	let callsLoaded = $state(false);
	let people = $state<WorldPerson[]>([]);
	let selectedId = $state('');
	let detail = $state<AdminPersonaDetail | null>(null);
	let busy = $state(false);
	let actionBusy = $state(false);
	let error = $state('');
	let requestSeq = 0;

	const worldPerson = $derived(people.find((p) => p.id === selectedId) ?? null);
	const gauge = $derived(
		projectBudgetGauge(report ? callsInMonth(calls, report.time) : [], report?.limit ?? 0)
	);
	const selectedIndex = $derived(people.findIndex((p) => p.id === selectedId));
	const prevPerson = $derived(selectedIndex > 0 ? people[selectedIndex - 1] : null);
	const nextPerson = $derived(
		selectedIndex >= 0 && selectedIndex < people.length - 1 ? people[selectedIndex + 1] : null
	);

	async function loadRoster(preferredId = ''): Promise<void> {
		const seq = ++requestSeq;
		busy = true;
		error = '';
		try {
			const [nextReport, callsResult] = await Promise.all([
				client.admin.getWorldStatus(),
				client.admin
					.listLlmCalls()
					.then((list) => ({ ok: true as const, list: list ?? [] }))
					.catch(() => ({ ok: false as const, list: [] as AdminCall[] }))
			]);
			if (seq !== requestSeq) {
				return;
			}
			report = nextReport;
			calls = callsResult.list;
			callsLoaded = callsResult.ok;
			people = nextReport.people;
			const target = preferredId || nextReport.people[0]?.id || '';
			if (target) {
				await select(target);
			}
		} catch {
			if (seq !== requestSeq) {
				return;
			}
			error = '펜팔 목록을 불러오지 못했어요.';
		} finally {
			if (seq === requestSeq) {
				busy = false;
			}
		}
	}

	async function refreshRoster(): Promise<void> {
		try {
			const [nextReport, callsResult] = await Promise.all([
				client.admin.getWorldStatus(),
				client.admin
					.listLlmCalls()
					.then((list) => ({ ok: true as const, list: list ?? [] }))
					.catch(() => ({ ok: false as const, list: calls }))
			]);
			report = nextReport;
			if (callsResult.ok) {
				calls = callsResult.list;
				callsLoaded = true;
			}
			people = nextReport.people;
		} catch {
			// Keep current state when background refresh fails.
		}
	}

	async function select(id: string): Promise<void> {
		if (!id) {
			return;
		}
		const seq = ++requestSeq;
		selectedId = id;
		busy = true;
		error = '';
		try {
			const result = await client.admin.getPersonaDetail(id);
			if (seq !== requestSeq) {
				return;
			}
			detail = result;
		} catch {
			if (seq !== requestSeq) {
				return;
			}
			detail = null;
			error = '페르소나 설정을 불러오지 못했어요.';
		} finally {
			if (seq === requestSeq) {
				busy = false;
			}
		}
	}

	async function togglePause(): Promise<void> {
		const person = worldPerson;
		if (!person || actionBusy) {
			return;
		}
		const currentlyPaused = person.status === 'paused';
		actionBusy = true;
		error = '';
		try {
			await client.admin.setPersonaPaused(person.id, !currentlyPaused);
			notify(currentlyPaused ? '캐릭터 월드를 재개했어요' : '캐릭터 월드를 정지했어요');
			await refreshRoster();
		} catch {
			error = '상태를 변경하지 못했어요.';
		} finally {
			actionBusy = false;
		}
	}

	async function triggerTick(options?: { clearBackoff?: boolean }): Promise<void> {
		const person = worldPerson;
		if (!person || actionBusy) {
			return;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.triggerPersonaTick(person.id, options);
			notify(
				options?.clearBackoff
					? '백오프를 해제하고 수동 1회 실행을 마쳤어요'
					: '수동 1회 실행을 마쳤어요'
			);
			await refreshRoster();
		} catch (err) {
			error =
				err instanceof ApiError
					? tickFailureReasonLabel(err.reason)
					: '수동 틱을 실행하지 못했어요. 호출 중지·예산·워커 상태를 확인해 주세요.';
		} finally {
			actionBusy = false;
		}
	}

	async function updateScene(input: {
		headline: string;
		goal: string | null;
		anchors: WorldAnchors;
	}): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.updateWorldScene(selectedId, input);
			notify('단기 기억(오늘의 장면)을 저장했어요');
			await refreshRoster();
			return true;
		} catch {
			error = '오늘의 장면을 저장하지 못했어요. 글자 수 제한을 확인해 주세요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function updateSeasons(digests: SeasonDigest[]): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.updateSeasonDigests(selectedId, digests);
			notify('장기 기억(계절별 연대기)을 저장했어요');
			await refreshRoster();
			return true;
		} catch {
			error = '계절별 연대기를 저장하지 못했어요. 최대 4개까지 입력할 수 있어요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function updateEpisode(
		seq: number,
		input: { text: string; milestone: string | null; keywords: string[] }
	): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.updateEpisode(selectedId, seq, input);
			notify('에피소드를 수정했어요');
			await refreshRoster();
			return true;
		} catch {
			error = '에피소드를 수정하지 못했어요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function deleteEpisode(seq: number): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.deleteEpisode(selectedId, seq);
			notify('에피소드를 삭제했어요');
			await refreshRoster();
			return true;
		} catch {
			error = '에피소드를 삭제하지 못했어요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function saveOverride(patch: PersonaOverridePatch): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			const updated = await client.admin.savePersonaOverride(selectedId, patch);
			detail = updated;
			notify('페르소나 설정을 오버라이드 저장했어요');
			await refreshRoster();
			return true;
		} catch {
			error = '설정을 저장하지 못했어요. 속내 유출·방언 호환·인물 수(3~5명)를 확인해 주세요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function resetOverride(): Promise<boolean> {
		if (!selectedId || actionBusy) {
			return false;
		}
		actionBusy = true;
		error = '';
		try {
			await client.admin.resetPersonaOverride(selectedId);
			const refreshed = await client.admin.getPersonaDetail(selectedId);
			detail = refreshed;
			notify('원본 YAML 기본값으로 되돌렸어요');
			await refreshRoster();
			return true;
		} catch {
			error = '기본값으로 되돌리지 못했어요.';
			return false;
		} finally {
			actionBusy = false;
		}
	}

	async function dryRunReply(input: {
		stage: 1 | 2 | 3;
		letter: string;
		override?: PersonaOverridePatch;
	}): Promise<DryRunResult | null> {
		if (!selectedId || actionBusy) {
			return null;
		}
		actionBusy = true;
		error = '';
		try {
			const result = await client.admin.dryRunPersonaReply(selectedId, input);
			notify('답장 테스트를 마쳤어요 (DB 미저장)');
			return result;
		} catch (err) {
			error =
				err instanceof ApiError
					? tickFailureReasonLabel(err.reason)
					: '답장 테스트를 실행하지 못했어요.';
			return null;
		} finally {
			actionBusy = false;
		}
	}

	return {
		get report() {
			return report;
		},
		get gauge() {
			return gauge;
		},
		get callsLoaded() {
			return callsLoaded;
		},
		get people() {
			return people;
		},
		get selectedId() {
			return selectedId;
		},
		get worldPerson() {
			return worldPerson;
		},
		get selectedIndex() {
			return selectedIndex;
		},
		get prevPerson() {
			return prevPerson;
		},
		get nextPerson() {
			return nextPerson;
		},
		get detail() {
			return detail;
		},
		get busy() {
			return busy;
		},
		get actionBusy() {
			return actionBusy;
		},
		get error() {
			return error;
		},
		loadRoster,
		select,
		togglePause,
		triggerTick,
		updateScene,
		updateSeasons,
		updateEpisode,
		deleteEpisode,
		saveOverride,
		resetOverride,
		dryRunReply
	};
}
