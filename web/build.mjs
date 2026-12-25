import { execFileSync } from 'node:child_process';
import { cpSync, existsSync, mkdtempSync, rmSync } from 'node:fs';
import { resolve } from 'node:path';

const args = ['build', ...process.argv.slice(2)];
const single = args.includes('single');
if (single || existsSync('src/routes/prototype/penpal')) {
	// Local preview routes contain development-only endpoints and unshipped assets.
	const cwd = mkdtempSync('.preview-build-');
	try {
		for (const path of ['package.json', 'src', 'static', 'tsconfig.json', 'vite.config.ts']) {
			cpSync(path, resolve(cwd, path), {
				recursive: true,
				filter: (source) => resolve(source) !== resolve('src/routes/prototype/penpal')
			});
		}
		execFileSync('vite', args, { cwd, stdio: 'inherit' });
		if (single) {
			cpSync(resolve(cwd, 'build/index.html'), '../prototype/index.html');
		} else {
			rmSync('build', { recursive: true, force: true });
			cpSync(resolve(cwd, 'build'), 'build', { recursive: true });
		}
	} finally {
		rmSync(cwd, { recursive: true, force: true });
	}
} else {
	execFileSync('vite', args, { stdio: 'inherit' });
}
