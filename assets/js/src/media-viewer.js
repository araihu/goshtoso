// The viewport owns zoom and pointer capture. This layer decides whether a
// contact that began at fit may navigate, dismiss, or toggle the chrome.
(() => {
  "use strict";
  if (customElements.get("gs-media-viewer")) return;

  const reduced = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
  const clamp = (value, min, max) => Math.min(max, Math.max(min, value));
  const point = event => ({x: event.clientX, y: event.clientY});
  const distance = (a, b) => Math.hypot(a.x - b.x, a.y - b.y);

  function gestures(viewer, signal) {
    const view = viewer.viewport;
    const contacts = new Set();
    let drag, tap, timer, frame;
    function cancelTap() {
      clearTimeout(timer);
      tap = null;
    }
    function release() {
      drag = null;
      view.style.removeProperty("translate");
      view.removeAttribute("data-pulling");
    }
    function reset() {
      cancelAnimationFrame(frame);
      cancelTap();
      release();
      contacts.clear();
    }
    function glide({vx, vy}) {
      if (reduced()) return;
      let last = performance.now();
      function tick(now) {
        const elapsed = Math.min(40, now - last);
        last = now;
        const x = view.scrollLeft, y = view.scrollTop;
        view.scrollBy(vx * elapsed, vy * elapsed);
        const decay = Math.exp(-elapsed / 165);
        vx *= decay;
        vy *= decay;
        if ((x !== view.scrollLeft || y !== view.scrollTop) && Math.hypot(vx, vy) > 0.05) {
          frame = requestAnimationFrame(tick);
        }
      }
      frame = requestAnimationFrame(tick);
    }
    function activate(at) {
      if (tap && distance(at, tap) <= 28) {
        cancelTap();
        if (view.scale > 1) return view.fit();
        if (view.firstElementChild instanceof SVGSVGElement) return view.zoom(2.5, at);
        const rect = view.firstElementChild.getBoundingClientRect();
        if (rect.height >= 2 * rect.width && rect.width + 1 < view.clientWidth) view.fitWidth(at);
        else if (rect.width >= 2 * rect.height && rect.height + 1 < view.clientHeight) view.fitHeight(at);
        else view.zoom(2.5, at);
        return;
      }
      cancelTap();
      tap = at;
      timer = setTimeout(() => {
        tap = null;
        viewer.toggleControls();
      }, 300);
    }

    view.addEventListener("pointerdown", event => {
      if (!viewer.expanded || !view.ready || event.button !== 0 || event.target.closest("a,button")) return;
      cancelAnimationFrame(frame);
      contacts.add(event.pointerId);
      if (contacts.size > 1) {
        cancelTap();
        release();
        return;
      }
      const start = point(event);
      const touch = event.pointerType === "touch";
      const edge = start.x < 20 || start.x > window.innerWidth - 20;
      drag = {start, id: event.pointerId, touch, moved: false, last: start,
        time: event.timeStamp, navigate: touch && !edge && view.scale <= 1};
      if (!touch) view.setPointerCapture(event.pointerId);
    }, {signal});

    view.addEventListener("pointermove", event => {
      if (drag?.id !== event.pointerId) return;
      const at = point(event);
      const dx = at.x - drag.start.x, dy = at.y - drag.start.y;
      const elapsed = Math.max(1, event.timeStamp - drag.time);
      drag.vx = clamp((drag.last.x - at.x) / elapsed, -2, 2);
      drag.vy = clamp((drag.last.y - at.y) / elapsed, -2, 2);
      drag.last = at;
      drag.time = event.timeStamp;
      if (!drag.moved && distance(at, drag.start) > 10) {
        cancelTap();
        drag.moved = true;
        if (Math.abs(dx) > Math.abs(dy) * 1.3) drag.axis = "x";
        else if (dy > Math.abs(dx) * 1.3) drag.axis = "y";
      }
      if (!drag.navigate || !drag.axis || view.scale > 1) return;
      view.setAttribute("data-pulling", "");
      if (drag.axis === "y") view.style.translate = "0 " + Math.max(0, dy * 0.65) + "px";
      else if (viewer.gallery) view.style.translate = dx * 0.45 + "px 0";
    }, {signal});

    function finish(event) {
      contacts.delete(event.pointerId);
      if (drag?.id !== event.pointerId) return;
      const gesture = drag;
      release();
      if (event.type !== "pointerup") return cancelTap();
      const dx = event.clientX - gesture.start.x, dy = event.clientY - gesture.start.y;
      if (!gesture.moved && distance(point(event), gesture.start) <= 10) return activate(point(event));
      if (!gesture.navigate || view.scale > 1) {
        if (gesture.touch && view.scale > 1 && gesture.moved && event.timeStamp - gesture.time < 70) glide(gesture);
        return;
      }
      if (gesture.axis === "x" && Math.abs(dx) >= clamp(view.clientWidth * 0.18, 56, 112) &&
          Math.abs(dx) > Math.abs(dy) * 1.3) viewer.gallery?.step(dx < 0 ? 1 : -1);
      if (gesture.axis === "y" && dy >= clamp(view.clientHeight * 0.18, 84, 160) &&
          dy > Math.abs(dx) * 1.3) viewer.dismiss("pull");
    }
    for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
      view.addEventListener(type, finish, {signal});
    }
    for (const type of ["wheel", "keydown", "pointerdown"]) {
      viewer.addEventListener(type, event => {
        cancelAnimationFrame(frame);
        if (!view.contains(event.target)) cancelTap();
      }, {signal, capture: true});
    }
    signal.addEventListener("abort", reset);
    return reset;
  }

  function validate(items) {
    const keys = new Set();
    for (const item of items) {
      if (!item || typeof item.key !== "string" || !item.key || keys.has(item.key) ||
          typeof item.src !== "string" || !item.src) throw new TypeError("Invalid gallery key or source");
      keys.add(item.key);
    }
  }

  class Gallery {
    #request;
    #items;
    #viewer;
    #strip;
    #more;
    constructor(viewer) {
      this.#viewer = viewer;
      this.#strip = viewer.querySelector("[data-viewer-strip]");
      this.#items = JSON.parse(viewer.dataset.items);
      validate(this.#items);
      this.#more = {previous: viewer.hasAttribute("data-has-previous"), next: viewer.hasAttribute("data-has-next")};
      this.render();
    }
    get index() { return this.#items.findIndex(item => item.key === this.#viewer.selectedKey); }
    get current() { return this.#items[this.index]; }

    render() {
      const focusKey = this.#strip.contains(document.activeElement) && document.activeElement.dataset.viewerKey;
      this.#strip.replaceChildren(...this.#items.map((item, index) => {
        const button = document.createElement("button");
        button.type = "button";
        button.dataset.viewerKey = item.key;
        button.setAttribute("aria-label", item.alt || item.caption || String(index + 1));
        button.textContent = String(index + 1);
        if (item.thumbnail) {
          const img = new Image();
          img.alt = "";
          img.loading = "lazy";
          img.addEventListener("error", () => img.remove(), {once: true});
          img.src = item.thumbnail;
          button.append(img);
        }
        return button;
      }));
      this.update();
      if (focusKey) {
        const target = Array.from(this.#strip.children).find(button => button.dataset.viewerKey === focusKey);
        target?.focus({preventScroll: true});
      }
    }

    update() {
      const viewer = this.#viewer;
      const index = this.index;
      const current = this.#items[index];
      const known = !this.#more.previous && !this.#more.next;
      viewer.querySelector("[data-viewer-caption]").textContent = current?.caption || current?.alt || "";
      viewer.querySelector("[data-viewer-position]").textContent =
        current && known ? (index + 1) + " / " + this.#items.length : "";
      for (const [direction, edge] of [["previous", index === 0], ["next", index === this.#items.length - 1]]) {
        const button = viewer.action(direction);
        button.setAttribute("aria-disabled", String(!current || (edge && !this.#more[direction])));
      }
      for (const button of this.#strip.children) {
        button.setAttribute("aria-current", String(button.dataset.viewerKey === current?.key));
      }
      this.reveal();
    }

    reveal() {
      const active = this.#strip.querySelector('[aria-current="true"]');
      if (active) this.#strip.scrollLeft = active.offsetLeft - (this.#strip.clientWidth - active.offsetWidth) / 2;
    }

    cancel() {
      this.#request?.abort();
      this.#request = null;
      this.#viewer.feedback("");
    }

    select(key) {
      const item = this.#items.find(candidate => candidate.key === key);
      if (!item) return false;
      if (item === this.current) return true;
      this.cancel();
      this.#viewer.dataset.selected = key;
      this.#viewer.showItem(item);
      this.update();
      this.#viewer.emit("select", {key, item: {...item}});
      return true;
    }

    setItems(items, {hasPrevious = this.#more.previous, hasNext = this.#more.next} = {}) {
      validate(items);
      const old = this.current;
      this.cancel();
      this.#items = items.map(item => ({...item}));
      this.#more = {previous: hasPrevious, next: hasNext};
      const current = this.current;
      const viewer = this.#viewer;
      if (!current) {
        viewer.viewport.replaceChildren();
        delete viewer.dataset.selected;
        if (old) viewer.dismiss("removed", old.key);
      } else if (current.src !== old?.src) {
        viewer.showItem(current, true);
      } else if (viewer.viewport.firstElementChild) {
        viewer.viewport.firstElementChild.alt = current.alt || "";
      }
      this.render();
    }

    step(delta) {
      const neighbor = this.#items[this.index + delta];
      if (neighbor) return this.select(neighbor.key);
      const direction = delta < 0 ? "previous" : "next";
      if (this.current && this.#more[direction] && !this.#request) this.#load(direction, delta);
      return false;
    }

    async #load(direction, delta) {
      const viewer = this.#viewer;
      const controller = new AbortController();
      this.#request = controller;
      const key = viewer.selectedKey;
      let result;
      viewer.feedback(viewer.dataset.loading);
      try {
        viewer.emit("request", {direction, key, signal: controller.signal,
          respondWith(page) { result = page; }});
        const page = await result;
        if (controller.signal.aborted) return;
        const before = delta < 0;
        const items = before ? [...page.items, ...this.#items] : [...this.#items, ...page.items];
        if (!page.items.length && page.hasMore) throw new Error("Empty continuation");
        this.#request = null;
        this.setItems(items, before ? {hasPrevious: !!page.hasMore} : {hasNext: !!page.hasMore});
        if (page.items.length) this.step(delta);
      } catch {
        if (controller.signal.aborted) return;
        this.#request = null;
        viewer.feedback(viewer.dataset.pageError, () => this.step(delta));
      }
    }
  }

  class MediaViewer extends HTMLElement {
    #life;
    #stage;
    #dialog;
    #opener;
    #inline;
    #retry;
    #cancelGesture;
    #revision = 0;
    #imageLife;
    #fullscreenLabel;

    connectedCallback() {
      if (this.#life) return;
      this.#life = new AbortController();
      const {signal} = this.#life;
      // A registered element can connect before its children are parsed.
      if (document.readyState === "loading" && !this.querySelector("[data-viewer-stage]")) {
        document.addEventListener("DOMContentLoaded", () => this.#mount(signal), {signal, once: true});
      } else this.#mount(signal);
    }

    #mount(signal) {
      this.#stage = this.querySelector("[data-viewer-stage]");
      this.#dialog = this.querySelector(":scope > dialog");
      this.viewport = this.querySelector("gs-media-viewport");
      if (!this.viewport || !this.#stage) return;
      if (this.hasAttribute("data-items")) {
        this.gallery ??= new Gallery(this);
        this.gallery.reveal();
      }
      this.#cancelGesture = gestures(this, signal);
      this.addEventListener("click", event => this.#click(event), {signal});
      this.addEventListener("keydown", event => this.#key(event), {signal});
      this.addEventListener("focusin", event => {
        if (event.target !== this.viewport) this.#showControls();
      }, {signal});
      this.viewport.addEventListener("dblclick", event => {
        if (!this.expanded && !event.target.closest("a,button") && !event.sourceCapabilities?.firesTouchEvents) {
          this.open();
        }
      }, {signal});
      this.#dialog?.addEventListener("cancel", event => {
        event.preventDefault();
        this.dismiss("cancel");
      }, {signal});
      this.#dialog?.addEventListener("close", () => {
        if (!this.#dialog.open && this.#inline) this.#return("close");
      }, {signal});
      if (this.hasAttribute("data-host-dialog")) {
        this.closest("dialog")?.addEventListener("close", () => this.reset(), {signal});
      }
      const fullscreen = this.action("fullscreen");
      if (fullscreen) {
        this.#fullscreenLabel ??= fullscreen.title;
        fullscreen.hidden = !this.#stage.requestFullscreen || document.fullscreenEnabled === false;
        document.addEventListener("fullscreenchange", () => {
          fullscreen.title = document.fullscreenElement === this.#stage ?
            this.dataset.exitLabel : this.#fullscreenLabel;
          fullscreen.setAttribute("aria-label", fullscreen.title);
          this.#layout();
        }, {signal});
      }
      for (const type of ["resize", "scroll"]) {
        window.visualViewport?.addEventListener(type, () => this.#layout(), {signal});
      }
      this.action("tools").setAttribute("aria-expanded", "false");
      this.#layout();
      this.#observeImage();
    }

    disconnectedCallback() {
      this.#life?.abort();
      this.#life = null;
      if (!this.viewport) return;
      this.reset();
      if (this.#inline) this.#return("detached");
    }

    get expanded() { return this.hasAttribute("data-host-dialog") || !!this.#dialog?.open; }
    get selectedKey() { return this.dataset.selected; }
    get selectedItem() { return this.gallery?.current && {...this.gallery.current}; }
    select(key) { return this.gallery?.select(key) ?? false; }
    setItems(items, options) { this.gallery?.setItems(items, options); }
    next() { return this.gallery?.step(1); }
    previous() { return this.gallery?.step(-1); }

    emit(name, detail) {
      this.dispatchEvent(new CustomEvent("gs-media-" + name, {detail, bubbles: true}));
    }

    action(name) { return this.querySelector('[data-viewer-action="' + name + '"]'); }

    feedback(text, retry) {
      const status = this.querySelector("[data-viewer-feedback]");
      status.querySelector("span").textContent = text;
      status.toggleAttribute("hidden", !text);
      this.action("retry").hidden = !retry;
      this.#retry = retry;
    }

    #observeImage() {
      this.#imageLife?.abort();
      const image = this.viewport.firstElementChild;
      if (!(image instanceof HTMLImageElement)) return;
      const revision = ++this.#revision;
      const update = () => {
        if (this.#revision !== revision || image !== this.viewport.firstElementChild) return;
        this.#imageLife?.abort();
        if (image.naturalWidth) this.feedback("");
        else this.feedback(this.dataset.imageError, () => {
          const copy = image.cloneNode();
          this.viewport.replaceChildren(copy);
          this.#observeImage();
        });
      };
      if (image.complete) update();
      else {
        this.feedback(this.dataset.loading);
        this.#imageLife = new AbortController();
        const options = {once: true, signal: this.#imageLife.signal};
        image.addEventListener("load", update, options);
        image.addEventListener("error", update, options);
      }
    }

    async showItem(item, upgrade = false) {
      this.#cancelGesture();
      this.viewport.cancelInteraction();
      const image = new Image();
      image.alt = item.alt || "";
      image.src = item.src;
      if (!upgrade) {
        this.viewport.replaceChildren(image);
        this.viewport.resize();
        this.#observeImage();
        return;
      }
      const revision = ++this.#revision;
      const applied = await this.viewport.replaceSource(image, {preserveView: true});
      if (revision !== this.#revision) return;
      if (!applied) this.feedback(this.dataset.imageError, () => this.showItem(item, true));
    }

    reset() {
      this.#imageLife?.abort();
      this.#revision++;
      this.#cancelGesture?.();
      this.viewport.cancelInteraction();
      this.gallery?.cancel();
      this.feedback("");
      this.#tools(false);
      this.#showControls();
    }

    open(opener = this.action("expand")) {
      if (!this.#dialog || this.#dialog.open || !this.isConnected) return false;
      const view = this.viewport;
      this.#opener = opener;
      this.#inline = {key: this.selectedKey, mode: view.mode, scale: view.scale,
        left: view.scrollLeft, top: view.scrollTop};
      this.style.setProperty("--gs-inline-height", this.#stage.offsetHeight + "px");
      this.#tools(false);
      this.#dialog.append(this.#stage);
      view.setAttribute("expanded", "");
      this.#dialog.showModal();
      this.#layout();
      this.#observeImage();
      view.fit();
      view.focus({preventScroll: true});
      this.gallery?.reveal();
      this.emit("open", {key: this.selectedKey});
      return true;
    }

    #layout() {
      const vv = window.visualViewport;
      if (!this.#dialog?.open || !vv) return;
      const style = this.#dialog.style;
      style.width = vv.width + "px";
      style.height = vv.height + "px";
      style.left = vv.offsetLeft + "px";
      style.top = vv.offsetTop + "px";
      this.viewport.resize();
    }

    dismiss(reason = "close", key = this.selectedKey) {
      if (reason === "cancel" && !this.querySelector("[data-viewer-tools]").hidden) {
        this.#tools(false);
        this.action("tools").focus({preventScroll: true});
        return;
      }
      if (document.fullscreenElement === this.#stage) {
        document.exitFullscreen().catch(() => {});
        if (reason !== "removed") return;
      }
      if (this.#inline) this.#return(reason, key);
      else {
        this.reset();
        this.emit("dismiss", {reason, key});
      }
    }

    #return(reason, key = this.selectedKey) {
      const saved = this.#inline;
      this.#inline = null;
      this.reset();
      this.#dialog.close();
      this.viewport.removeAttribute("expanded");
      this.insertBefore(this.#stage, this.#dialog);
      this.style.removeProperty("--gs-inline-height");
      const view = this.viewport;
      if (this.isConnected) {
        if (saved.key === this.selectedKey) {
          if (saved.mode === "zoom") view.zoom(saved.scale);
          else if (saved.mode === "width") view.fitWidth();
          else if (saved.mode === "height") view.fitHeight();
          else if (saved.mode === "actual") view.actualSize();
          else view.fit();
          view.scrollTo(saved.left, saved.top);
        } else view.fit();
        this.gallery?.reveal();
        this.#observeImage();
      }
      const opener = this.#opener;
      this.#opener = null;
      const fallback = opener?.id && this.ownerDocument.getElementById(opener.id);
      const target = opener?.isConnected ? opener : fallback || this.ownerDocument.getElementById(this.id)?.action?.("expand");
      target?.focus({preventScroll: true});
      this.emit("dismiss", {reason, key});
    }

    #showControls() { this.removeAttribute("data-immersive"); }
    toggleControls() {
      if (!this.expanded) return;
      if (this.hasAttribute("data-immersive")) return this.#showControls();
      this.#tools(false);
      this.viewport.focus({preventScroll: true});
      this.setAttribute("data-immersive", "");
    }

    #tools(show) {
      this.querySelector("[data-viewer-tools]").hidden = !show;
      this.action("tools").setAttribute("aria-expanded", String(show));
    }

    async #fullscreen() {
      if (document.fullscreenElement === this.#stage) return this.dismiss("fullscreen");
      try {
        await this.#stage.requestFullscreen();
      } catch {
        // The CSS-sized dialog stays open on platforms that reject fullscreen.
        if (this.expanded) this.viewport.focus({preventScroll: true});
      }
    }

    #click(event) {
      const button = event.target.closest("button");
      if (!button || button.getAttribute("aria-disabled") === "true") return;
      if (button.dataset.viewerKey) return this.select(button.dataset.viewerKey);
      switch (button.dataset.viewerAction) {
        case "expand": this.open(button); break;
        case "close": this.dismiss(); break;
        case "fullscreen": this.#fullscreen(); break;
        case "previous": this.previous(); break;
        case "next": this.next(); break;
        case "retry": this.#retry?.(); break;
        case "tools": this.#tools(this.querySelector("[data-viewer-tools]").hidden); break;
      }
    }

    #key(event) {
      if (event.defaultPrevented || event.ctrlKey || event.metaKey || event.altKey) return;
      this.#showControls();
      if (event.key === "Escape" && (this.hasAttribute("data-host-dialog") ||
          !this.querySelector("[data-viewer-tools]").hidden)) {
        this.dismiss("cancel");
      } else if (event.target === this.viewport && this.viewport.scale <= 1 && this.gallery) {
        if (event.key === "ArrowLeft") this.previous();
        else if (event.key === "ArrowRight") this.next();
        else return;
      } else return;
      event.preventDefault();
      event.stopPropagation();
    }
  }

  customElements.define("gs-media-viewer", MediaViewer);
})();
