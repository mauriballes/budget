import '../css/app.css';
import { createInertiaApp, router } from '@inertiajs/svelte';
import { toast } from 'svelte-sonner';
import AppLayout from './layouts/app-layout.svelte';

router.on('flash', (event) => {
	const { success } = event.detail.flash;
	if (typeof success === 'string') toast.success(success);
});

void createInertiaApp({
	layout: (name, page) => (name === 'Login' || !(page.props as { auth?: { user?: unknown } }).auth?.user ? undefined : AppLayout),
	progress: { color: '#171717' }
});
