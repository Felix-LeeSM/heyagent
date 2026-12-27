import type { AdminPersonaDetail, WorldPerson } from '#lib/domain/operator.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';

export function createPersonaDetailState(client: ApiClient = apiClient) {
	let people = $state<WorldPerson[]>([]);
	let selectedId = $state('');
	let detail = $state<AdminPersonaDetail | null>(null);
	let busy = $state(false);
	let error = $state('');
	let requestSeq = 0;

	async function loadRoster(preferredId = ''): Promise<void> {
		const seq = ++requestSeq;
		busy = true;
		error = '';
		try {
			const report = await client.admin.getWorldStatus();
			if (seq !== requestSeq) {
				return;
			}
			people = report.people;
			const target = preferredId || report.people[0]?.id || '';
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

	return {
		get people() {
			return people;
		},
		get selectedId() {
			return selectedId;
		},
		get detail() {
			return detail;
		},
		get busy() {
			return busy;
		},
		get error() {
			return error;
		},
		loadRoster,
		select
	};
}
