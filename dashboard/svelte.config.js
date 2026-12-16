import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

const config = {
	preprocess: vitePreprocess(),
	kit: {
		adapter: adapter({
			pages: '../internal/dashboard/dist',
			assets: '../internal/dashboard/dist',
			fallback: 'index.html',
			strict: false
		})
	}
};

export default config;
