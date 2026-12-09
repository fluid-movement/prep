// <prep-copy> copies its own row's issue ID. It holds a <code> with the ID,
// a button (an icon) and a status line; clicking the ID or the button copies. When the clipboard API refuses (or is missing),
// it selects the ID and says to press the copy shortcut.
export class PrepCopy extends HTMLElement {
	#timer = 0;

	constructor() {
		super();
		this.addEventListener("click", (event) => {
			if (event.target instanceof Element && event.target.closest("button, code")) this.copy();
		});
	}

	get idElement() {
		return this.querySelector("code");
	}

	async copy() {
		const code = this.idElement;
		if (!code) return;
		try {
			await navigator.clipboard.writeText(code.textContent.trim());
			this.#say("Copied");
		} catch {
			getSelection()?.selectAllChildren(code);
			this.#say("Press Cmd+C or Ctrl+C to copy");
		}
	}

	#say(message) {
		const status = this.querySelector(".copy-status");
		if (!status) return;
		status.textContent = message;
		clearTimeout(this.#timer);
		this.#timer = setTimeout(() => (status.textContent = ""), 4000);
	}
}

customElements.define("prep-copy", PrepCopy);
