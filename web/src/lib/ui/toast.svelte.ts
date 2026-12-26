let current = $state<string | null>(null);
let seq = $state(0);
let timer: ReturnType<typeof setTimeout> | null = null;

export const toast = {
	get text(): string | null {
		return current;
	},
	get seq(): number {
		return seq;
	},
	show(message: string, durationMs = 2600): void {
		if (timer) {
			clearTimeout(timer);
		}
		current = message;
		seq += 1;
		timer = setTimeout(() => {
			current = null;
			timer = null;
		}, durationMs);
	},
	clear(): void {
		if (timer) {
			clearTimeout(timer);
			timer = null;
		}
		current = null;
	}
};
