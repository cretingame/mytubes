import tailwindcss from '@tailwindcss/vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vite';
import { viteSingleFile } from 'vite-plugin-singlefile';

export default defineConfig({
  // Plain Vite + Svelte keeps the output to one HTML file. The plugin is
  // build-only; the dev server keeps normal module loading for fast iteration.
  plugins: [tailwindcss(), svelte(), viteSingleFile()],
  build: {
    outDir: 'build'
  }
});
