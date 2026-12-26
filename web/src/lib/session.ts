export type Account = { id: number; admin: boolean };

export async function api<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
	const form = body instanceof FormData;
	const response = await fetch(`/api/${path}`, {
		method,
		credentials: 'same-origin',
		cache: 'no-store',
		redirect: 'error',
		headers: body !== undefined && !form ? { 'Content-Type': 'application/json' } : {},
		body: form ? body : JSON.stringify(body)
	});
	if (!response.ok) {
		throw new Error('요청을 완료하지 못했어요.');
	}
	return response.status === 204 ? (undefined as T) : response.json();
}

export async function passkey(code: string) {
	let credential: Credential | null;
	if (code) {
		const options = await api<{ publicKey: PublicKeyCredentialCreationOptionsJSON }>(
			'auth/register/start',
			'POST',
			{ code }
		);
		credential = await navigator.credentials.create({
			publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(options.publicKey)
		});
	} else {
		const options = await api<{ publicKey: PublicKeyCredentialRequestOptionsJSON }>(
			'auth/login/start',
			'POST'
		);
		credential = await navigator.credentials.get({
			publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(options.publicKey)
		});
	}
	if (!(credential instanceof PublicKeyCredential)) {
		throw new Error('인증을 취소했어요.');
	}
	await api('auth/finish', 'POST', credential.toJSON());
	return api<Account>('session');
}
