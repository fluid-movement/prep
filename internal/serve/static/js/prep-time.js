// Pages carry absolute times as <time datetime="...">; the browser shows
// them short and relative to now ("now", "5m", "3h", "2d" under seven
// days, then "Dec 9", or "Dec 9, 2025" in another year), with the absolute
// time as the tooltip.
const minute = 60;
const hour = 3600;
const day = 24 * hour;

export function relativeText(then, now = Date.now()) {
	const seconds = Math.round(Math.abs(now - then) / 1000);
	if (seconds < minute) return "now";
	if (seconds < hour) return `${Math.floor(seconds / minute)}m`;
	if (seconds < day) return `${Math.floor(seconds / hour)}h`;
	if (seconds < 7 * day) return `${Math.floor(seconds / day)}d`;
	const date = new Date(then);
	const sameYear = date.getFullYear() === new Date(now).getFullYear();
	return date.toLocaleDateString("en-US", sameYear ? { month: "short", day: "numeric" } : { month: "short", day: "numeric", year: "numeric" });
}

export function formatTimes(root) {
	for (const time of root.querySelectorAll("time[datetime]")) {
		const then = Date.parse(time.getAttribute("datetime"));
		if (Number.isNaN(then)) continue;
		if (!time.title) time.title = time.textContent;
		time.textContent = relativeText(then);
	}
}
