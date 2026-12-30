import type { Errors } from '@inertiajs/core';
import { toast } from 'svelte-sonner';

export const firstError = (errors: Record<string, string | string[] | undefined>) => {
	const first = Object.values(errors).find((e) => e !== undefined);
	const message = Array.isArray(first) ? first[0] : first;
	return message && message[0].toUpperCase() + message.slice(1);
};

export const toastErrors = {
	preserveScroll: true,
	onError: (errors: Errors) => {
		const message = firstError(errors);
		if (message) toast.error(message);
	}
};
