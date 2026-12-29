export type ComposePhoto = {
	blob: Blob;
	src: string;
};

export type ComposeSendResult = {
	ok: boolean;
	error: string;
};

export type ComposeDeps = {
	loadDraft: (accountId: number, personaId: string) => string;
	saveDraft: (accountId: number, personaId: string, text: string) => boolean;
	resizeImage: (file: File) => Promise<Blob>;
	sendLetter: (
		accountId: number,
		personaId: string,
		text: string,
		blobs: Blob[]
	) => Promise<ComposeSendResult>;
	notify: (message: string) => void;
	onSent: () => Promise<void>;
	onDraftChange?: (saved: boolean) => void;
	onAfterSend?: () => void;
	createObjectUrl?: (blob: Blob) => string;
	revokeObjectUrl?: (url: string) => void;
};

export const COMPOSE_MAX_CHARS = 2000;
export const COMPOSE_MAX_PHOTOS = 2;

export type ComposeState = ReturnType<typeof createComposeState>;

export function createComposeState(deps: ComposeDeps) {
	const createUrl = deps.createObjectUrl ?? ((blob: Blob) => URL.createObjectURL(blob));
	const revokeUrl = deps.revokeObjectUrl ?? ((url: string) => URL.revokeObjectURL(url));

	let text = $state('');
	let loadedKey = '';
	let targetEpoch = 0;
	let disposed = false;
	let draftSaved = $state(false);
	let photos = $state<ComposePhoto[]>([]);
	let error = $state('');
	let busy = $state(false);

	const count = $derived(Array.from(text).length);
	const canSend = $derived(
		!busy && count <= COMPOSE_MAX_CHARS && (Boolean(text.trim()) || photos.length > 0)
	);

	function clearPhotos(): void {
		for (const p of photos) {
			revokeUrl(p.src);
		}
		photos = [];
	}

	function removePhoto(src: string): void {
		revokeUrl(src);
		photos = photos.filter((p) => p.src !== src);
	}

	function syncTarget(accountId: number, personaId: string): void {
		if (disposed) {
			return;
		}
		const nextKey = `${accountId}:${personaId}`;
		if (nextKey !== loadedKey) {
			loadedKey = nextKey;
			targetEpoch += 1;
			busy = false;
			clearPhotos();
			error = '';
			const loaded = deps.loadDraft(accountId, personaId);
			text = loaded;
			draftSaved = Boolean(loaded);
		}
	}

	function updateText(accountId: number, personaId: string, next: string): void {
		text = next;
		const saved = deps.saveDraft(accountId, personaId, next);
		draftSaved = saved;
		deps.onDraftChange?.(saved);
	}

	function clearError(): void {
		error = '';
	}

	function dispose(): void {
		disposed = true;
		targetEpoch += 1;
		clearPhotos();
	}

	function isStale(epoch: number): boolean {
		return disposed || epoch !== targetEpoch;
	}

	async function resizeAndAppend(files: File[], epoch: number): Promise<void> {
		for (const file of files) {
			const blob = await deps.resizeImage(file);
			if (isStale(epoch)) {
				return;
			}
			photos.push({ blob, src: createUrl(blob) });
		}
	}

	async function addFiles(files: File[]): Promise<void> {
		if (busy || disposed) {
			return;
		}
		if (files.length + photos.length > COMPOSE_MAX_PHOTOS) {
			error = '사진은 두 장까지 첨부할 수 있어요.';
			return;
		}
		const epoch = targetEpoch;
		busy = true;
		error = '';
		try {
			await resizeAndAppend(files, epoch);
		} catch {
			if (!isStale(epoch)) {
				error = '사진을 열지 못했어요. 20MB 이하, 가로세로 비율 4대1 이내의 사진을 골라 주세요.';
			}
		} finally {
			if (!isStale(epoch)) {
				busy = false;
			}
		}
	}

	async function send(
		accountId: number,
		personaId: string,
		recipientName: string
	): Promise<boolean> {
		if (!canSend || disposed) {
			return false;
		}
		const epoch = targetEpoch;
		busy = true;
		error = '';
		try {
			const res = await deps.sendLetter(
				accountId,
				personaId,
				text,
				photos.map((p) => p.blob)
			);
			const stale = isStale(epoch);
			if (!res.ok) {
				if (stale) {
					deps.notify(`${recipientName}님에게 편지를 보내지 못했어요. 다시 확인해 주세요.`);
				} else {
					error = res.error;
				}
				return false;
			}
			if (stale) {
				deps.onDraftChange?.(false);
				deps.notify(`${recipientName}님에게 편지를 보냈어요`);
				return true;
			}
			clearPhotos();
			text = '';
			draftSaved = false;
			deps.onDraftChange?.(false);
			deps.onAfterSend?.();
			deps.notify(`${recipientName}님에게 편지를 보냈어요`);
			await deps.onSent();
			return true;
		} finally {
			if (!isStale(epoch)) {
				busy = false;
			}
		}
	}

	return {
		get text() {
			return text;
		},
		get draftSaved() {
			return draftSaved;
		},
		get photos() {
			return photos;
		},
		get error() {
			return error;
		},
		get busy() {
			return busy;
		},
		get count() {
			return count;
		},
		get canSend() {
			return canSend;
		},
		syncTarget,
		updateText,
		addFiles,
		removePhoto,
		clearPhotos,
		clearError,
		dispose,
		send
	};
}
