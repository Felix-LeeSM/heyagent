export class ApiError extends Error {
	readonly status: number;
	readonly reason?: string;

	constructor(status: number, message = '요청을 완료하지 못했어요.', reason?: string) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.reason = reason;
	}
}

export type HttpTransport = <T>(path: string, method?: string, body?: unknown) => Promise<T>;

export async function httpRequest<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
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
		let reason: string | undefined;
		try {
			const data = (await response.json()) as { reason?: unknown };
			if (typeof data?.reason === 'string' && data.reason) {
				reason = data.reason;
			}
		} catch {
			// Ignore non-JSON error responses.
		}
		throw new ApiError(response.status, '요청을 완료하지 못했어요.', reason);
	}
	return response.status === 204 ? (undefined as T) : response.json();
}
