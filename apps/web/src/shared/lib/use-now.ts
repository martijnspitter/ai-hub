import { useEffect, useState } from "react";

/**
 * The time now in milliseconds, read again every `everyMs` while `active`; it stands still otherwise, so nothing ticks
 * when nobody looks at a clock. It is timer behaviour, so it lives here and not in a use case.
 */
export function useNow(active: boolean, everyMs: number): number {
	const [now, setNow] = useState(() => Date.now());
	useEffect(() => {
		if (!active) {
			return;
		}
		setNow(Date.now());
		const tick = setInterval(() => setNow(Date.now()), everyMs);
		return () => clearInterval(tick);
	}, [active, everyMs]);
	return now;
}
