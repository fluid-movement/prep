// Pages carry absolute times as <time datetime="...">; the browser shows
// them relative to now, with the absolute time as the tooltip.
const units = [
	["year", 365 * 24 * 3600],
	["month", 30 * 24 * 3600],
	["day", 24 * 3600],
	["hour", 3600],
	["minute", 60],
];

const relative = new Intl.RelativeTimeFormat(undefined, { numeric: "auto" });

export function relativeText(then, now = Date.now()) {
	const seconds = Math.round((then - now) / 1000);
	for (const [unit, size] of units) {
		if (Math.abs(seconds) >= size) return relative.format(Math.round(seconds / size), unit);
	}
	return relative.format(0, "second");
}

export function formatTimes(root) {
	for (const time of root.querySelectorAll("time[datetime]")) {
		const then = Date.parse(time.getAttribute("datetime"));
		if (Number.isNaN(then)) continue;
		if (!time.title) time.title = time.textContent;
		time.textContent = relativeText(then);
	}
}
