/**
 * Top layer(dialog showModal, popover)는 부모 레이아웃을 벗어나므로, 가장 가까운 앱 영역(data-modal-area)과
 * 그 둥근 프레임(data-modal-frame)의 위치를 CSS 변수로 넘겨 받는다. 영역이 없으면 화면 전체를 쓴다.
 */
export function followFrame(el: HTMLElement): () => void {
	const area = el.parentElement?.closest<HTMLElement>('[data-modal-area]') ?? null;
	const clip = area?.closest<HTMLElement>('[data-modal-frame]') ?? area;
	if (!(area && clip)) {
		return () => undefined;
	}
	const sync = (): void => {
		const c = clip.getBoundingClientRect();
		const a = area.getBoundingClientRect();
		const vars: Record<string, string> = {
			'--clip-top': `${c.top}px`,
			'--clip-left': `${c.left}px`,
			'--clip-width': `${c.width}px`,
			'--clip-height': `${c.height}px`,
			'--clip-radius': getComputedStyle(clip).borderRadius,
			'--area-top': `${a.top - c.top}px`,
			'--area-left': `${a.left - c.left}px`,
			'--area-width': `${a.width}px`,
			'--area-height': `${a.height}px`
		};
		for (const [name, value] of Object.entries(vars)) {
			el.style.setProperty(name, value);
		}
	};
	el.setAttribute('data-framed', '');
	sync();
	const observer = new ResizeObserver(sync);
	observer.observe(area);
	observer.observe(clip);
	window.addEventListener('resize', sync);
	window.addEventListener('scroll', sync, { capture: true, passive: true });
	return () => {
		observer.disconnect();
		window.removeEventListener('resize', sync);
		window.removeEventListener('scroll', sync, { capture: true });
	};
}
