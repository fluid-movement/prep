// <prep-live> keeps the page it wraps current. While the tab is visible it
// holds an event stream for the page's own URL: "hello" names the server's
// build (another build than this page's reloads the page), "view" carries
// the rendered page, which is morphed into <main> so scroll position and
// open <details> stay; "updated" says the daemon runs another build now. A lost stream shows "disconnected" and is retried at
// a capped interval.
import { Idiomorph } from "./vendor/idiomorph.esm.js";
import { formatTimes } from "./prep-time.js";

const retryMin = 1000;
const retryMax = 15000;

export class PrepLive extends HTMLElement {
	#source = null;
	#retry = 0;
	#delay = retryMin;

	connectedCallback() {
		formatTimes(this);
		document.addEventListener("visibilitychange", this.#visibility);
		this.#visibility();
	}

	disconnectedCallback() {
		document.removeEventListener("visibilitychange", this.#visibility);
		this.#close();
	}

	#visibility = () => {
		if (document.visibilityState === "visible") this.#open();
		else this.#close();
	};

	get status() {
		return this.querySelector(".live-status");
	}

	#open() {
		if (this.#source || this.hasAttribute("static")) return;
		const source = new EventSource(location.pathname + location.search);
		this.#source = source;
		source.addEventListener("open", () => {
			this.#delay = retryMin;
			this.#show(false);
		});
		source.addEventListener("hello", (event) => {
			const build = JSON.parse(event.data).build;
			if (build !== this.getAttribute("build")) location.reload();
		});
		source.addEventListener("view", (event) => this.#morph(event.data));
		source.addEventListener("updated", (event) => this.#notice(event.data));
		source.addEventListener("error", () => {
			this.#show(true);
			// The browser retries a dropped stream itself; a refused one
			// (server restarting) is closed and retried here with backoff.
			if (source.readyState === EventSource.CLOSED) {
				this.#close();
				clearTimeout(this.#retry);
				this.#retry = setTimeout(() => this.#visibility(), this.#delay);
				this.#delay = Math.min(this.#delay * 2, retryMax);
			}
		});
	}

	#close() {
		clearTimeout(this.#retry);
		this.#source?.close();
		this.#source = null;
	}

	#notice(message) {
		const notice = this.querySelector(".live-notice");
		if (!notice) return;
		notice.textContent = message;
		notice.hidden = false;
	}

	#show(disconnected) {
		const status = this.status;
		if (status) status.hidden = !disconnected;
	}

	#morph(html) {
		const next = new DOMParser().parseFromString(html, "text/html");
		const main = this.querySelector("main");
		const incoming = next.querySelector("main");
		if (!main || !incoming) return;
		document.title = next.title;
		Idiomorph.morph(main, incoming, {
			morphStyle: "innerHTML",
			ignoreActiveValue: true,
			callbacks: {
				// Open and closed <details> are the reader's; the server
				// renders their default only.
				beforeAttributeUpdated: (name, node) => !(name === "open" && node.localName === "details"),
			},
		});
		formatTimes(main);
	}
}

customElements.define("prep-live", PrepLive);
