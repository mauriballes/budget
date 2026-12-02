import type { Currency } from '#lib/types.js';

function xsrfToken(): string {
	const cookie = document.cookie.split('; ').find((c) => c.startsWith('XSRF-TOKEN='));
	return cookie ? decodeURIComponent(cookie.slice('XSRF-TOKEN='.length)) : '';
}

export async function suggestCategory(text: string, currency: Currency): Promise<{ category_id: number | null }> {
	const res = await fetch('/v1/suggest', {
		method: 'POST',
		credentials: 'include',
		headers: { Accept: 'application/json', 'Content-Type': 'application/json', 'X-XSRF-TOKEN': xsrfToken() },
		body: JSON.stringify({ text, currency })
	});
	const data = await res.json().catch(() => null);
	if (!res.ok) throw new Error((data as { error?: string } | null)?.error ?? res.statusText);
	return data as { category_id: number | null };
}
