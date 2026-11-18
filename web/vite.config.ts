import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

// The UI is a static SPA embedded in the Go binary (internal/static). Go serves
// index.html for every non-/v1 path, so client-side routes deep-link fine.
export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
				// Force runes mode for the project, except for libraries. Can be removed in svelte 6.
				runes: ({ filename }) =>
					filename.split(/[/\\]/).includes('node_modules') ? undefined : true
			},
			adapter: adapter({
				pages: '../internal/static/dist',
				assets: '../internal/static/dist',
				fallback: 'index.html',
				strict: false
			})
		})
	],
	server: {
		proxy: {
			'/v1': 'http://127.0.0.1:8080'
		}
	}
});
