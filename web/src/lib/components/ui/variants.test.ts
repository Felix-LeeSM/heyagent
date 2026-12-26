import { describe, expect, it } from 'vitest';
import { badgeVariants } from './badge/badge.svelte';
import { buttonVariants } from './button/button.svelte';
import { cardVariants } from './card/card.svelte';

describe('ui variants', () => {
	it('produces default and soft button classes without legacy class names', () => {
		const primary = buttonVariants();
		expect(primary).toContain('bg-primary');
		expect(primary).toContain('text-primary-foreground');
		expect(primary).toContain('text-caption');
		expect(primary).not.toContain('soft-cta');

		const soft = buttonVariants({ variant: 'soft', size: 'mini' });
		expect(soft).toContain('bg-accent-soft');
		expect(soft).toContain('text-accent');
		expect(soft).not.toContain('t-mini-btn');

		const unstyled = buttonVariants({ variant: 'unstyled', size: 'none' });
		expect(unstyled).toContain('bg-transparent');
		expect(unstyled).not.toContain('min-h-11');
	});

	it('maps badge tones to Cool Sage semantic tokens', () => {
		expect(badgeVariants({ tone: 'accent' })).toContain('text-accent');
		expect(badgeVariants({ tone: 'warn' })).toContain('bg-confirm-bg');
		expect(badgeVariants({ tone: 'danger' })).toContain('bg-error-bg');
		expect(badgeVariants({ tone: 'ok' })).toContain('bg-ok-bg');
		expect(badgeVariants({ tone: 'info' })).toContain('bg-info-bg');
		expect(badgeVariants({ tone: 'neutral' })).not.toContain('status-chip');
	});

	it('maps card variants to surface, muted, and bordered tokens', () => {
		expect(cardVariants()).toContain('bg-card');
		expect(cardVariants({ variant: 'muted' })).toContain('bg-tile');
		expect(cardVariants({ variant: 'bordered' })).toContain('border-border');
	});
});
