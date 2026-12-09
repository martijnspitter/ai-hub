const units = ["B", "KB", "MB", "GB", "TB"] as const;

/** A size for people: `0 B`, `512 B`, `1.5 KB`, `460 MB`, `2.3 GB` (1024 steps, one decimal below ten, none above). */
export function formatBytes(bytes: number): string {
	let value = Math.max(0, bytes);
	let unit = 0;
	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit += 1;
	}
	const text = unit === 0 || value >= 10 ? String(Math.round(value)) : value.toFixed(1);
	return `${text.replace(/\.0$/, "")} ${units[unit]}`;
}
