(() => {
  const id = "__numbered_grid_overlay__";
  const existing = document.getElementById(id);

  if (existing) {
    existing._cleanup?.();
    existing.remove();
    return;
  }

  const cellSize = 50;
  const overlay = document.createElement("div");
  overlay.id = id;

  overlay.style.cssText = `
    position: fixed !important;
    inset: 0 !important;
    z-index: 2147483647 !important;
    pointer-events: none !important;
    display: grid !important;
    overflow: hidden !important;
  `;

  const render = () => {
    const columns = Math.ceil(window.innerWidth / cellSize);
    const rows = Math.ceil(window.innerHeight / cellSize);

    overlay.style.setProperty(
      "grid-template-columns",
      `repeat(${columns}, ${cellSize}px)`,
      "important"
    );

    overlay.style.setProperty(
      "grid-template-rows",
      `repeat(${rows}, ${cellSize}px)`,
      "important"
    );

    overlay.replaceChildren();

    for (let number = 1; number <= columns * rows; number++) {
      const cell = document.createElement("div");
      cell.textContent = number;

      cell.style.cssText = `
        box-sizing: border-box !important;
        display: block !important;
        width: ${cellSize}px !important;
        height: ${cellSize}px !important;
        padding: 3px !important;
        border-right: 1px solid rgba(255, 0, 0, .35) !important;
        border-bottom: 1px solid rgba(255, 0, 0, .35) !important;
        color: red !important;
        background: rgba(255, 255, 255, .08) !important;
        font: 11px/1 Arial, sans-serif !important;
        text-align: left !important;
      `;

      overlay.appendChild(cell);
    }
  };

  window.addEventListener("resize", render);
  overlay._cleanup = () => window.removeEventListener("resize", render);

  document.documentElement.appendChild(overlay);
  render();
})();
