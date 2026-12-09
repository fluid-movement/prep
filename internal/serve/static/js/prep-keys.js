// Keyboard navigation. j/k or the arrow keys move a selection over the rows
// of the page (aria-current), Enter opens the selected row, / focuses the
// filter, c copies the selected ID, g then p, i or k goes to the overview,
// the project's issues or its knowledge, and ? opens the key help. Keys are
// ignored while typing in a field and when a modifier is held. The selection
// is kept by row id, so a live morph does not lose it.
const rowSelector = '[data-c="row"][id]';
const chordMs = 1500;

const help = [
	[["j", "k"], "Move down / up (also the arrow keys)"],
	[["Enter"], "Open the selected row"],
	[["/"], "Filter"],
	[["c"], "Copy the selected ID"],
	[["g", "p"], "Go to projects"],
	[["g", "i"], "Go to the project's issues"],
	[["g", "k"], "Go to the project's knowledge"],
	[["?"], "Show or hide this help"],
];

let selected = "";
let chord = 0;
let dialog = null;

export function typing(target) {
	if (!(target instanceof Element)) return false;
	return target.closest("input, textarea, select, [contenteditable]:not([contenteditable=false])") !== null;
}

function rows() {
	return [...document.querySelectorAll(rowSelector)].filter((row) => row.checkVisibility?.() ?? true);
}

function current() {
	return selected ? document.getElementById(selected) : null;
}

function paint() {
	for (const row of document.querySelectorAll(`${rowSelector}[aria-current]`)) {
		if (row.id !== selected) row.removeAttribute("aria-current");
	}
	const row = current();
	if (row) row.setAttribute("aria-current", "true");
	return row;
}

function move(step) {
	const list = rows();
	if (!list.length) return;
	const at = list.findIndex((row) => row.id === selected);
	const next = at < 0 ? (step > 0 ? 0 : list.length - 1) : Math.min(Math.max(at + step, 0), list.length - 1);
	selected = list[next].id;
	paint()?.scrollIntoView({ block: "nearest" });
}

function project() {
	const m = location.pathname.match(/^\/p\/[^/]+\//);
	return m ? m[0] : "";
}

function go(key) {
	const base = project();
	if (key === "p") location.assign("/");
	else if (key === "i" && base) location.assign(base);
	else if (key === "k" && base) location.assign(base + "k/");
}

function copySelected() {
	const row = current();
	const copy = row ? row.querySelector("prep-copy") : document.querySelector("main prep-copy");
	copy?.copy?.();
}

function open() {
	current()?.querySelector(".row-title")?.click();
}

export function toggleHelp() {
	if (!dialog) {
		dialog = document.createElement("dialog");
		dialog.className = "keys-help";
		dialog.setAttribute("aria-labelledby", "keys-help-title");
		const title = document.createElement("h2");
		title.id = "keys-help-title";
		title.textContent = "Keyboard";
		const list = document.createElement("dl");
		for (const [keys, what] of help) {
			const dt = document.createElement("dt");
			const dd = document.createElement("dd");
			for (const k of keys) {
				const kbd = document.createElement("kbd");
				kbd.textContent = k;
				dt.append(kbd, " ");
			}
			dd.textContent = what;
			list.append(dt, dd);
		}
		const close = document.createElement("button");
		close.type = "button";
		close.textContent = "Close";
		close.addEventListener("click", () => dialog.close());
		dialog.addEventListener("click", (event) => {
			if (event.target === dialog) dialog.close();
		});
		dialog.append(title, list, close);
		document.body.append(dialog);
	}
	if (dialog.open) dialog.close();
	else dialog.showModal();
}

export function onKey(event) {
	if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
	if (typing(event.target)) return;
	if (dialog?.open) return; // the dialog handles Escape itself
	const key = event.key;
	if (chord) {
		clearTimeout(chord);
		chord = 0;
		if (/^[pik]$/.test(key)) {
			event.preventDefault();
			go(key);
		}
		return;
	}
	const onControl = event.target instanceof Element && event.target.closest("a, button, summary, select");
	switch (key) {
		case "j":
		case "ArrowDown":
			event.preventDefault();
			move(1);
			break;
		case "k":
		case "ArrowUp":
			event.preventDefault();
			move(-1);
			break;
		case "Enter":
			if (!onControl && current()) {
				event.preventDefault();
				open();
			}
			break;
		case "/": {
			const input = document.querySelector('[data-c="filter"] input');
			if (input) {
				event.preventDefault();
				input.focus();
				input.select?.();
			}
			break;
		}
		case "c":
			event.preventDefault();
			copySelected();
			break;
		case "g":
			chord = setTimeout(() => (chord = 0), chordMs);
			break;
		case "?":
			event.preventDefault();
			toggleHelp();
			break;
	}
}

document.addEventListener("keydown", onKey);
// A morph drops attributes the server does not render: put the selection back.
document.addEventListener("prep:morphed", paint);
document.addEventListener("click", (event) => {
	if (event.target instanceof Element && event.target.closest("[data-keys-help]")) toggleHelp();
});
