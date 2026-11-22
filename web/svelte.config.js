import adapter from '@sveltejs/adapter-static';
import { vitePreprocess } from '@sveltejs/vite-plugin-svelte';

/** @type {import('@sveltejs/kit').Config} */
const config = {
  preprocess: vitePreprocess(),
  kit: {
    // SPA mode: the Go server serves any client route from build/index.html.
    adapter: adapter({ fallback: 'index.html' })
  }
};

export default config;
