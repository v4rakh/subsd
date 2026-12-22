import { defineConfig, mergeConfig } from 'vitest/config';
import viteConfig from './vite.config';

export default mergeConfig(
	viteConfig,
	defineConfig({
		test: {
			environment: 'jsdom',
			globals: true,
			// without the github-actions reporter, which writes a job summary in Forgejo
			reporters: ['default'],
			setupFiles: []
		}
	})
);
