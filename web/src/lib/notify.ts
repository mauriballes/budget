import { toast } from 'svelte-sonner';

export async function attempt<T>(fn: () => Promise<T>, success?: string): Promise<T | undefined> {
	try {
		const result = await fn();
		if (success) toast.success(success);
		return result;
	} catch (e) {
		toast.error(e instanceof Error ? e.message : String(e));
		return undefined;
	}
}
