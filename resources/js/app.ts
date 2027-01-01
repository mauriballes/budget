import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/svelte';
import { toast } from 'svelte-sonner';
import AdminLayout from './layouts/admin-layout.svelte';
import AppLayout from './layouts/app-layout.svelte';
import { shared } from './lib/shared.svelte.js';

router.on('flash', (event) => {
	const { success, error } = event.detail.flash;
	if (typeof success === 'string') toast.success(success);
	if (typeof error === 'string') toast.error(error);
});

router.on('before', (event) => {
	if (shared.budget) event.detail.visit.headers['X-Budget'] = String(shared.budget.id);
});

void createInertiaApp({
	layout: (name, page) => {
		const props = page.props as { auth?: { user?: unknown }; budget?: unknown };
		if (name === 'Login' || name === 'Join' || !props.auth?.user) return undefined;
		return props.budget ? AppLayout : AdminLayout;
	},
	progress: { color: 'var(--emerald)' }
});
