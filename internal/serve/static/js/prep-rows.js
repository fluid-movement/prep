// What keyboard and live updates share about the rows of a page: one
// selector for the rows (issue rows and knowledge entries), the list a
// detail page was opened from (for previous and next), and the change
// tracking behind the live flash.
export const rowSelector = '[data-c="row"][id], [data-c="entry"][id]';
export const titleSelector = ".row-title, .entry-title";
const detailSelector = '[data-c="rail"]';
const listKey = "prep-list";

// The visible rows of a list page. A detail page (it has the properties
// rail) has none: its linked records are links, not a list to move over.
export function pageRows(doc = document) {
	if (doc.querySelector(detailSelector)) return [];
	return [...doc.querySelectorAll(rowSelector)].filter((row) => row.checkVisibility?.() ?? true);
}

// The path of the page a link leads to.
function pathOf(link) {
	try {
		return new URL(link.href, location.href).pathname;
	} catch {
		return "";
	}
}

// Remembers the visible rows of this list page, in order, as the list the
// next detail page was opened from.
export function saveList(rows, store = globalThis.sessionStorage) {
	const items = rows.map((row) => row.querySelector(titleSelector)).filter(Boolean).map(pathOf).filter(Boolean);
	try {
		store.setItem(listKey, JSON.stringify(items));
	} catch {
		// Storage refused: previous and next stay a no-op.
	}
}

export function loadList(store = globalThis.sessionStorage) {
	try {
		const items = JSON.parse(store.getItem(listKey));
		return Array.isArray(items) ? items : [];
	} catch {
		return [];
	}
}

// The path of the item step places before (-1) or after (1) path in items,
// or "" when path is not in the list or there is no such item.
export function neighbour(items, path, step) {
	const at = items.indexOf(path);
	return at < 0 ? "" : (items[at + step] ?? "");
}

// Rows by id, as the server rendered them. A row of the live page also
// carries what scripts added (selection, copy labels, formatted times,
// the flash); those are stripped so it compares equal to its rendering.
export function snapshot(root) {
	const rows = new Map();
	for (const row of root.querySelectorAll(rowSelector)) {
		const copy = row.cloneNode(true);
		for (const el of [copy, ...copy.querySelectorAll("*")]) {
			el.removeAttribute("aria-current");
			el.removeAttribute("data-changed");
		}
		for (const button of copy.querySelectorAll("prep-copy button")) {
			button.removeAttribute("aria-label");
			button.removeAttribute("title");
		}
		for (const time of copy.querySelectorAll("time")) {
			time.removeAttribute("title");
			time.textContent = "";
		}
		rows.set(row.id, copy.outerHTML);
	}
	return rows;
}

// Tracks the rows between renderings: update(next) returns the ids whose
// rendering differs from the previous one (new rows included).
export class RowChanges {
	#last;

	constructor(initial) {
		this.#last = initial;
	}

	update(next) {
		const changed = [];
		for (const [id, html] of next) {
			if (this.#last.get(id) !== html) changed.push(id);
		}
		this.#last = next;
		return changed;
	}
}
