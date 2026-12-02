import tailwindcss from '@tailwindcss/vite';
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		sveltekit({
			compilerOptions: {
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
