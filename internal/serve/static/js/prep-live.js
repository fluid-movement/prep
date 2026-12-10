// <prep-live> keeps the page it wraps current. While the tab is visible it
// holds an event stream for the page's own URL: "hello" names the server's
// build (another build than this page's reloads the page), "view" carries
// the rendered page, which is morphed into <main> so scroll position and
// open <details> stay; "updated" says the daemon runs another build now. A
// lost stream shows "disconnected" and is retried at a capped interval.
// A message or morph that fails shows the disconnected state and reloads the
// page, at most once (a sessionStorage flag, cleared by the next good view).
// Relative times are re-formatted every 60 s. The header's [data-live-dot],
// when the page has one, shows the state (live, reconnecting), and rows
// whose rendering changed get data-changed for two seconds (a background
// fade, see live.css).
import { Idiomorph } from "./vendor/idiomorph.esm.js";
import { formatTimes } from "./prep-time.js";
import { labelCopies } from "./prep-copy.js";
import { RowChanges, rowSelector, snapshot } from "./prep-rows.js";

const retryMin = 1000;
const retryMax = 15000;
const tickEvery = 60000;
const changedFor = 2000;
const guardKey = "prep-live-reloaded";

function guard(op) {
	try {
		if (op === "get") return sessionStorage.getItem(guardKey) === "1";
		if (op === "set") sessionStorage.setItem(guardKey, "1");
		else sessionStorage.removeItem(guardKey);
	} catch {
		// Storage refused: treat the reload as already used, so it cannot loop.
		return op === "get";
	}
	return false;
}

export class PrepLive extends HTMLElement {
	#source = null;
	#retry = 0;
	#delay = retryMin;
	#ticker = 0;
	#rows;

	connectedCallback() {
		// The baseline for the first change: the page as rendered, before
		// scripts rewrite times and labels.
		this.#rows ??= new RowChanges(snapshot(this));
		formatTimes(this);
		labelCopies(this);
		document.addEventListener("visibilitychange", this.#visibility);
		addEventListener("pageshow", this.#visibility);
		this.#visibility();
	}

	disconnectedCallback() {
		document.removeEventListener("visibilitychange", this.#visibility);
		removeEventListener("pageshow", this.#visibility);
		this.#close();
		clearInterval(this.#ticker);
		this.#ticker = 0;
	}

	#visibility = () => {
		if (document.visibilityState === "visible") {
			formatTimes(this);
			if (!this.#ticker) this.#ticker = setInterval(() => formatTimes(this), tickEvery);
			this.#open();
		} else {
			clearInterval(this.#ticker);
			this.#ticker = 0;
			this.#close();
		}
	};

	get status() {
		return this.querySelector(".live-status");
	}

	#open() {
		if (this.#source || this.hasAttribute("static")) return;
		const source = new EventSource(location.pathname + location.search);
		this.#source = source;
		this.#dot("reconnecting");
		source.addEventListener("open", () => {
			this.#delay = retryMin;
			this.#show(false);
		});
		source.addEventListener("hello", (event) => {
			try {
				const build = JSON.parse(event.data).build;
				if (build !== this.getAttribute("build")) this.#reload();
			} catch {
				this.#fail();
			}
		});
		source.addEventListener("view", (event) => {
			try {
				if (this.#morph(event.data)) guard("clear");
			} catch {
				this.#fail();
			}
		});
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

	#reload() {
		if (guard("get")) return;
		guard("set");
		location.reload();
	}

	#fail() {
		this.#show(true);
		this.#reload();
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
		this.#dot(disconnected ? "reconnecting" : "live");
	}

	#dot(state) {
		const dot = document.querySelector("[data-live-dot]");
		if (!dot) return;
		const label = state === "live" ? "Live" : "Reconnecting";
		dot.dataset.state = state;
		dot.title = label;
		const text = document.querySelector("[data-live-label]");
		if (text) text.textContent = label;
	}

	#morph(html) {
		const next = new DOMParser().parseFromString(html, "text/html");
		const main = this.querySelector("main");
		const incoming = next.querySelector("main");
		if (!main || !incoming) throw new Error("no <main> in the view");
		const changed = this.#rows.update(snapshot(incoming));
		document.title = next.title;
		// outerHTML: main itself is morphed to the incoming main. With innerHTML
		// the incoming <main> would be taken as a child of the old one, nesting
		// a second frame (and a second page gutter) inside it.
		Idiomorph.morph(main, incoming, {
			morphStyle: "outerHTML",
			ignoreActiveValue: true,
			callbacks: {
				beforeNodeMorphed: (node, to) =>
					// A formatted <time> that still shows the same instant stays as it is.
					!(
						node.localName === "time" &&
						to.localName === "time" &&
						node.getAttribute("datetime") === to.getAttribute("datetime")
					),
				// Open and closed <details> are the reader's; the server
				// renders their default only.
				beforeAttributeUpdated: (name, node) => !(name === "open" && node.localName === "details"),
			},
		});
		formatTimes(main);
		labelCopies(main);
		this.#flash(main, changed);
		document.dispatchEvent(new CustomEvent("prep:morphed"));
		return true;
	}

	#flash(main, ids) {
		const rows = ids.map((id) => main.querySelector(`[id="${CSS.escape(id)}"]`)).filter((row) => row?.matches(rowSelector));
		for (const row of rows) row.dataset.changed = "";
		if (rows.length) setTimeout(() => rows.forEach((row) => row.removeAttribute("data-changed")), changedFor);
	}
}

customElements.define("prep-live", PrepLive);
