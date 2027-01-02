/*!
 * Zoom, gesture and pan behavior adapted from araihu/margo, assets/media-viewer.js.
 * MIT License
 *
 * Copyright (c) 2026 AraiHu
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, and to permit persons to whom the Software is
 * furnished to do so, subject to the following conditions:
 *
 * The above copyright notice and this permission notice shall be included in all
 * copies or substantial portions of the Software.
 *
 * THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
 * IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
 * FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
 * AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
 * LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
 * OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
 * SOFTWARE.
 */
(() => {
  "use strict";
  if (customElements.get("gs-media-viewport")) return;

  const directions = {
    left: [-48, 0], right: [48, 0], up: [0, -48], down: [0, 48]
  };

  function dimensions(node) {
    if (node instanceof HTMLImageElement) {
      return {width: node.naturalWidth, height: node.naturalHeight};
    }
    if (node instanceof SVGSVGElement) return node.viewBox.baseVal;
    return null;
  }

  // Keep touch capture local to the expanded surface. An inline figure leaves
  // browser panning and zooming intact, even after a control has changed scale.
  function handlePointers(viewport, signal) {
    const points = new Map();
    let drag;
    let gesture;

    function position() {
      const [first, second = first] = points.values();
      if (!first) return null;
      return {
        x: (first.clientX + second.clientX) / 2,
        y: (first.clientY + second.clientY) / 2,
        distance: Math.hypot(first.clientX - second.clientX, first.clientY - second.clientY),
        left: viewport.scrollLeft, top: viewport.scrollTop
      };
    }

    function finish(event) {
      if (points.delete(event.pointerId)) gesture = position();
      if (drag?.pointerId === event.pointerId) {
        drag = null;
        viewport.removeAttribute("data-dragging");
      }
      if (viewport.hasPointerCapture(event.pointerId)) viewport.releasePointerCapture(event.pointerId);
    }

    function clear() {
      for (const pointer of points.values()) finish(pointer);
      if (drag) finish(drag);
    }

    viewport.addEventListener("pointerdown", event => {
      if (!viewport.ready || event.target.closest("a, button")) return;
      if (event.pointerType === "touch") {
        if (!viewport.hasAttribute("expanded")) return;
        if (drag) finish(drag);
        points.set(event.pointerId, event);
        gesture = position();
      } else {
        if (points.size || event.button > 1 || !viewport.hasAttribute("data-pan")) return;
        viewport.focus({preventScroll: true});
        drag = {
          pointerId: event.pointerId, mask: event.button === 1 ? 4 : 1,
          x: event.clientX, y: event.clientY, left: viewport.scrollLeft, top: viewport.scrollTop
        };
        viewport.setAttribute("data-dragging", "");
        event.preventDefault();
      }
      viewport.setPointerCapture(event.pointerId);
    }, {signal});

    viewport.addEventListener("pointermove", event => {
      if (drag?.pointerId === event.pointerId) {
        if (!(event.buttons & drag.mask)) return finish(event);
        viewport.scrollTo(drag.left + drag.x - event.clientX, drag.top + drag.y - event.clientY);
        return;
      }
      if (!points.has(event.pointerId)) return;
      points.set(event.pointerId, event);
      const next = position();
      if (points.size > 1) {
        const ratio = gesture.distance && next.distance ? next.distance / gesture.distance : 1;
        viewport.zoom(viewport.scale * ratio, next, gesture);
        gesture = next;
        return;
      }
      // Absolute anchors retain subpixel motion. Rebase only at the edge
      // so a reversal takes effect as soon as the finger changes direction.
      const left = gesture.left + gesture.x - next.x;
      const top = gesture.top + gesture.y - next.y;
      viewport.scrollTo(left, top);
      if (left < 0 || left > viewport.scrollWidth - viewport.clientWidth) {
        gesture.left = viewport.scrollLeft;
        gesture.x = next.x;
      }
      if (top < 0 || top > viewport.scrollHeight - viewport.clientHeight) {
        gesture.top = viewport.scrollTop;
        gesture.y = next.y;
      }
    }, {signal});

    for (const type of ["pointerup", "pointercancel", "lostpointercapture"]) {
      viewport.addEventListener(type, finish, {signal});
    }
    for (const type of ["mousedown", "auxclick"]) {
      viewport.addEventListener(type, event => {
        if (event.button === 1 && viewport.hasAttribute("data-pan") &&
            !event.target.closest("a, button")) event.preventDefault();
      }, {signal});
    }
    return clear;
  }

  class MediaViewport extends HTMLElement {
    mode = "fit";
    scale = 1;
    ready = false;
    #center = {x: 0.5, y: 0.5};
    #size;
    #bounds;
    #media;
    #pending;
    #life;
    #clearPointers;

    connectedCallback() {
      if (this.#life) return;
      this.#life = new AbortController();
      const {signal} = this.#life;
      this.#clearPointers = handlePointers(this, signal);
      this.addEventListener("keydown", event => this.#key(event), {signal});
      this.addEventListener("wheel", event => {
        if (!this.ready || !event.ctrlKey || event.altKey || event.metaKey || !event.deltaY) return;
        event.preventDefault();
        const unit = event.deltaMode === 1 ? 16 : event.deltaMode === 2 ? this.clientHeight : 1;
        const delta = Math.max(-240, Math.min(240, event.deltaY * unit));
        this.zoom(this.scale * Math.exp(-delta * 0.002), {x: event.clientX, y: event.clientY});
      }, {passive: false, signal});
      this.addEventListener("scroll", () => this.#remember(), {signal});
      this.addEventListener("load", event => {
        if (event.target === this.firstElementChild) this.resize();
      }, {capture: true, signal});
      const children = new MutationObserver(() => this.resize());
      children.observe(this, {childList: true});
      const observer = typeof ResizeObserver === "function" ? new ResizeObserver(() => this.resize()) : null;
      if (observer) observer.observe(this);
      else window.addEventListener("resize", () => this.resize(), {signal});
      signal.addEventListener("abort", () => {
        children.disconnect();
        observer?.disconnect();
      });
      this.resize();
    }

    disconnectedCallback() { this.dispose(); }

    dispose() {
      if (!this.#life) return;
      this.#life.abort();
      this.#life = null;
      this.#clearPointers();
      this.#pending = null;
      this.ready = false;
      this.removeAttribute("data-pan");
      this.removeAttribute("data-ready");
      this.ownerDocument.dispatchEvent(new CustomEvent("gs-media-detached", {detail: this.id}));
    }

    // Width and height are CSS pixels. The public zoom scale is relative
    // to the whole-image fit, even when the image is wider than 800% of it.
    get #fit() {
      return Math.min(1, this.clientWidth / this.#size.width, this.clientHeight / this.#size.height);
    }

    get maxScale() {
      return this.ready ? Math.max(8, 1 / this.#fit, this.clientWidth / this.#size.width,
        this.clientHeight / this.#size.height) : 1;
    }

    get #middle() {
      const rect = this.getBoundingClientRect();
      return {
        x: rect.left + this.clientLeft + this.clientWidth / 2,
        y: rect.top + this.clientTop + this.clientHeight / 2
      };
    }

    #point(anchor) {
      const rect = this.#media.getBoundingClientRect();
      return {x: (anchor.x - rect.left) / rect.width, y: (anchor.y - rect.top) / rect.height};
    }

    #remember() {
      // A resize can clamp scroll offsets before ResizeObserver runs.
      if (!this.ready || this.clientWidth !== this.#bounds.width ||
          this.clientHeight !== this.#bounds.height) return;
      this.#center = this.#point(this.#middle);
      this.#notify();
    }

    #notify() {
      this.dispatchEvent(new CustomEvent("gs-media-change", {bubbles: true}));
    }

    #paint(point, anchor) {
      const width = this.#size.width * this.#fit * this.scale;
      const height = this.#size.height * this.#fit * this.scale;
      this.style.setProperty("--gs-media-width", width + "px");
      this.style.setProperty("--gs-media-block-size", height + "px");
      this.style.setProperty("--gs-media-limit", "none");
      this.toggleAttribute("data-pan", width > this.clientWidth || height > this.clientHeight);
      const rect = this.#media.getBoundingClientRect();
      this.scrollBy(rect.left + rect.width * point.x - anchor.x, rect.top + rect.height * point.y - anchor.y);
      this.#remember();
    }

    #apply(mode, anchor) {
      this.mode = mode;
      if (!this.ready) return;
      const factors = {
        fit: this.#fit, actual: 1,
        width: this.clientWidth / this.#size.width,
        height: this.clientHeight / this.#size.height
      };
      this.scale = factors[mode] / this.#fit;
      const point = anchor ? this.#point(anchor) : mode === "fit" ? {x: 0.5, y: 0.5} : this.#center;
      this.#paint(point, anchor || this.#middle);
    }

    fit() { this.#apply("fit"); }
    fitWidth(anchor) { this.#apply("width", anchor); }
    fitHeight(anchor) { this.#apply("height", anchor); }
    actualSize() { this.#apply("actual"); }

    zoom(scale, anchor = this.#middle, origin = anchor) {
      if (!this.ready || !Number.isFinite(scale)) return;
      const point = this.#point(origin);
      this.mode = "zoom";
      this.scale = Math.max(0.25, Math.min(this.maxScale, scale));
      this.#paint(point, anchor);
    }

    resize() {
      if (!this.#life) return;
      const media = this.firstElementChild;
      if (media !== this.#media) {
        this.#clearPointers();
        this.#pending = null;
        this.#media = media;
        this.mode = "fit";
        this.#center = {x: 0.5, y: 0.5};
      }
      const size = dimensions(media);
      const width = this.clientWidth;
      const height = this.clientHeight;
      this.ready = !!(this.isConnected && width && height && size?.width && size.height);
      this.toggleAttribute("data-ready", this.ready);
      if (!this.ready) {
        this.#clearPointers();
        this.removeAttribute("data-pan");
        this.#notify();
        return;
      }
      if (media instanceof HTMLImageElement) media.draggable = false;
      this.#size = {width: size.width, height: size.height};
      this.#bounds = {width, height};
      if (this.mode === "zoom") {
        this.scale = Math.min(this.scale, this.maxScale);
        this.#paint(this.#center, this.#middle);
      } else this.#apply(this.mode);
    }

    cancelInteraction() {
      this.#pending = null;
      this.#clearPointers?.();
    }

    // Keep the old content visible while decoding. A later selection or
    // disconnection invalidates even a decode which cannot be aborted.
    async replaceSource(media, {preserveView = false} = {}) {
      if (!this.isConnected || !this.#life) return false;
      const token = {};
      this.#pending = token;
      if (media instanceof HTMLImageElement) {
        try { await media.decode(); } catch { return false; }
      }
      const size = dimensions(media);
      if (!size?.width || !size.height || this.#pending !== token) return false;
      this.#pending = null;
      this.#clearPointers();
      this.#media = preserveView ? media : null;
      this.replaceChildren(media);
      this.resize();
      return true;
    }

    #key(event) {
      if (event.target !== this || !this.ready || event.ctrlKey || event.metaKey || event.altKey) return;
      const key = event.key;
      if (key === "+" || key === "=") this.zoom(this.scale * 1.25);
      else if (key === "-" || key === "−") this.zoom(this.scale / 1.25);
      else if (key === "0" || key === "Home") this.fit();
      else {
        if (!key.startsWith("Arrow") || !this.hasAttribute("data-pan")) return;
        const direction = key.slice(5).toLowerCase();
        if (!Object.hasOwn(directions, direction)) return;
        this.scrollBy(...directions[direction]);
      }
      event.preventDefault();
    }
  }

  class MediaControls extends HTMLElement {
    #life;

    connectedCallback() {
      if (this.#life) return;
      this.#life = new AbortController();
      const {signal} = this.#life;
      this.addEventListener("click", event => {
        const button = event.target.closest("button[data-media-action]");
        const viewport = this.viewport;
        if (!button || !viewport?.ready) return;
        const action = button.dataset.mediaAction;
        if (action === "in") viewport.zoom(viewport.scale * 1.25);
        else if (action === "out") viewport.zoom(viewport.scale / 1.25);
        else if (action === "fit") viewport.fit();
        else if (action === "width") viewport.fitWidth();
        else if (action === "height") viewport.fitHeight();
        else if (action === "actual") viewport.actualSize();
        else if (Object.hasOwn(directions, action)) viewport.scrollBy(...directions[action]);
      }, {signal});
      this.ownerDocument.addEventListener("gs-media-change", event => {
        if (event.target === this.viewport) this.refresh();
      }, {signal});
      this.ownerDocument.addEventListener("gs-media-detached", event => {
        if (event.detail === this.getAttribute("for")) this.refresh();
      }, {signal});
      this.refresh();
    }

    disconnectedCallback() { this.dispose(); }

    dispose() {
      this.#life?.abort();
      this.#life = null;
    }

    get viewport() {
      return this.ownerDocument.getElementById(this.getAttribute("for"));
    }

    refresh() {
      const view = this.viewport;
      const output = this.querySelector("output[data-media-scale]");
      const label = view?.ready ? Math.round(view.scale * 100) + "%" : "";
      if (output && output.value !== label) output.value = label;
      const disabled = view?.ready ? {
        out: view.scale <= 0.25, in: view.scale >= view.maxScale,
        left: view.scrollLeft <= 0, up: view.scrollTop <= 0,
        right: view.scrollLeft + view.clientWidth >= view.scrollWidth,
        down: view.scrollTop + view.clientHeight >= view.scrollHeight
      } : {};
      for (const button of this.querySelectorAll("button[data-media-action]")) {
        const action = button.dataset.mediaAction;
        const inactive = !view?.ready || !!disabled[action];
        if (button.disabled !== inactive) button.disabled = inactive;
        if (["fit", "width", "height", "actual"].includes(action)) {
          const pressed = String(!!view?.ready && view.mode === action);
          if (button.getAttribute("aria-pressed") !== pressed) button.setAttribute("aria-pressed", pressed);
        }
      }
    }
  }

  customElements.define("gs-media-viewport", MediaViewport);
  customElements.define("gs-media-controls", MediaControls);
})();
