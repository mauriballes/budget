// Thin fetch wrapper for the Go /v1 API. Session auth rides on the cookie.

export class ApiError extends Error {
	constructor(
		message: string,
		readonly status: number,
		readonly data: unknown
	) {
		super(message);
	}
}

type Options = { method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'; body?: unknown };

export async function request<T>(path: string, { method = 'GET', body }: Options = {}): Promise<T> {
	const res = await fetch(path, {
		method,
		credentials: 'include',
		headers: body === undefined ? undefined : { 'Content-Type': 'application/json' },
		body: body === undefined ? undefined : JSON.stringify(body)
	});
	const text = await res.text();
	let data: unknown = null;
	if (text) {
		try {
			data = JSON.parse(text);
		} catch {
			data = { error: text };
		}
	}
	if (!res.ok) {
		const msg = (data as { error?: string } | null)?.error ?? res.statusText;
		throw new ApiError(msg, res.status, data);
	}
	return data as T;
}

export const get = <T>(path: string) => request<T>(path);
export const post = <T>(path: string, body: unknown = {}) => request<T>(path, { method: 'POST', body });
export const patch = <T>(path: string, body: unknown) => request<T>(path, { method: 'PATCH', body });
export const del = (path: string) => request<null>(path, { method: 'DELETE' });
