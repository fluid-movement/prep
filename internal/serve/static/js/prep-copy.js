// <prep-copy> copies its own row's issue ID. It holds a <code> with the ID
// and a button (an icon); clicking the ID or the button copies. Feedback
// goes through one polite live region, shared by every copy element and kept
// outside <main> so morphs leave it alone. The button is labelled "Copy ID of
// <title>" from the title of the row (or page) it sits in. When the clipboard
// API refuses (or is missing), the ID is selected and the message says to
// press the copy shortcut.
let region = null;
let timer = 0;

function announce(message) {
	if (!region || !region.isConnected) {
		region = document.createElement("div");
		region.className = "copy-live";
		region.setAttribute("role", "status");
		region.setAttribute("aria-live", "polite");
		document.body.append(region);
	}
	// A repeated message must be announced again: clear, then set.
	region.textContent = "";
	clearTimeout(timer);
	timer = setTimeout(() => {
		region.textContent = message;
		timer = setTimeout(() => (region.textContent = ""), 4000);
	}, 50);
}

function titleOf(copy) {
	const row = copy.closest('[data-c="row"]');
	const title = row ? row.querySelector(".row-title") : document.querySelector("main h1");
	return title?.textContent.trim() ?? "";
}

// Gives every copy button under root its "Copy ID of <title>" label.
export function labelCopies(root) {
	for (const copy of root.querySelectorAll("prep-copy")) label(copy);
}

function label(copy) {
	const button = copy.querySelector("button");
	const title = titleOf(copy);
	if (!button || !title) return;
	button.setAttribute("aria-label", `Copy ID of ${title}`);
	button.title = `Copy ID of ${title}`;
}

export class PrepCopy extends HTMLElement {
	constructor() {
		super();
		this.addEventListener("click", (event) => {
			if (event.target instanceof Element && event.target.closest("button, code")) this.copy();
		});
	}

	connectedCallback() {
		label(this);
	}

	get idElement() {
		return this.querySelector("code");
	}

	async copy() {
		const code = this.idElement;
		if (!code) return;
		try {
			await navigator.clipboard.writeText(code.textContent.trim());
			announce("Copied");
		} catch {
			getSelection()?.selectAllChildren(code);
			announce("Press Cmd+C or Ctrl+C to copy");
		}
	}
}

customElements.define("prep-copy", PrepCopy);
