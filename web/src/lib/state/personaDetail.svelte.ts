import type { AdminPersonaDetail, WorldPerson } from '#lib/domain/operator.ts';
import { type ApiClient, apiClient } from '#lib/platform/apiClient.ts';

export function createPersonaDetailState(client: ApiClient = apiClient) {
	let people = $state<WorldPerson[]>([]);
	let selectedId = $state('');
	let detail = $state<AdminPersonaDetail | null>(null);
	let busy = $state(false);
	let error = $state('');

	async function loadRoster(preferredId = ''): Promise<void> {
		busy = true;
		error = '';
		try {
			const report = await client.admin.getWorldStatus();
			people = report.people;
			const target =
				preferredId && report.people.some((p) => p.id === preferredId)
					? preferredId
					: preferredId || report.people[0]?.id || '';
			if (target) {
				await select(target);
			}
		} catch {
			error = '펜팔 목록을 불러오지 못했어요.';
		} finally {
			busy = false;
		}
	}

	async function select(id: string): Promise<void> {
		if (!id) {
			return;
		}
		selectedId = id;
		busy = true;
		error = '';
		try {
			detail = await client.admin.getPersonaDetail(id);
		} catch {
			detail = null;
			error = '페르소나 설정을 불러오지 못했어요.';
		} finally {
			busy = false;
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
