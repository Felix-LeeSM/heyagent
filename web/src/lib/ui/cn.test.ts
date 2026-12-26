import { describe, expect, it } from 'vitest';
import { cn } from './cn.ts';

describe('cn', () => {
	it('joins truthy class values and ignores empty inputs', () => {
		expect(cn('px-4', false, null, undefined, '', 'py-2')).toBe('px-4 py-2');
	});

	it('resolves conflicting Tailwind utilities using the last value', () => {
		expect(cn('px-4 py-2 bg-card text-ink-1', 'px-2 bg-accent text-on-accent')).toBe(
			'py-2 px-2 bg-accent text-on-accent'
		);
	});

	it('keeps semantic text color and custom font-size tokens distinct', () => {
		expect(cn('text-primary-foreground text-caption')).toBe('text-primary-foreground text-caption');
		expect(cn('text-accent text-micro', 'text-ink-1 text-body')).toBe('text-ink-1 text-body');
	});
});
