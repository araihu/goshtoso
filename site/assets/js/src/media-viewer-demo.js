(() => {
  if (customElements.get("gs-viewer-examples")) return;
  customElements.define("gs-viewer-examples", class extends HTMLElement {
    constructor() {
      super();
      let failOnce = true;
      this.addEventListener("click", event => {
        if (event.target.closest("#open-route")) this.querySelector("#route-dialog").showModal();
      });
      this.addEventListener("gs-media-dismiss", event => {
        if (event.target.id === "route") this.querySelector("#route-dialog").close();
      });
      this.addEventListener("gs-media-request", event => {
        if (event.target.id !== "collection") return;
        const {direction, respondWith, signal} = event.detail;
        respondWith(new Promise((resolve, reject) => {
          const timer = setTimeout(() => {
            const previous = direction === "previous";
            if (!previous && failOnce) {
              failOnce = false;
              reject(new Error("Example unavailable"));
              return;
            }
            const src = "/assets/images/cards/card-img-" + (previous ? "1" : "4") + ".webp";
            resolve({items: [{key: previous ? "laptop" : "headset", src, thumbnail: src,
              alt: previous ? "A laptop beside a robot penguin" : "A virtual reality headset",
              caption: previous ? "Creative company" : "Another world"}], hasMore: false});
          }, 400);
          signal.addEventListener("abort", () => clearTimeout(timer), {once: true});
        }));
      });
    }
  });
})();
