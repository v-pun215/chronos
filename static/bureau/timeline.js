const map = document.getElementById("timeline-map");
const picker = document.getElementById("branch-picker");
const detail = document.getElementById("branch-detail");
const pruneButton = document.getElementById("prune-button");
const pruneResult = document.getElementById("prune-result");
const branchCount = document.getElementById("branch-count");

let branches = [];
let selectedID = null;

function escapeHTML(value) {
  const element = document.createElement("span");
  element.textContent = value;
  return element.innerHTML;
}

function branchPosition(index) {
  return {
    x: 270 + index * 220,
    y: [106, 260, 82, 278][index % 4],
  };
}

function renderMap() {
  const active = branches.filter((branch) => branch.status === "ACTIVE").length;
  branchCount.textContent = `${active} ACTIVE BRANCH${active === 1 ? "" : "ES"}`;

  const prime = `<path d="M0 180 C160 180 208 168 365 180 S665 190 840 180 S1050 164 1200 180" fill="none" stroke="#d5a041" stroke-width="3" stroke-linecap="round" />`;
  const routes = branches
    .map((branch, index) => {
      const { x, y } = branchPosition(index);
      const color =
        branch.status === "PRUNED" ? "rgba(10,28,44,.35)" : "#b54a2c";
      const dash = branch.status === "PRUNED" ? 'stroke-dasharray="7 7"' : "";
      const labelY = y < 180 ? y - 14 : y + 22;
      const labelColor =
        branch.status === "PRUNED" ? "rgba(10,28,44,.55)" : "#0a1c2c";
      const labelText =
        branch.label.length > 18
          ? branch.label.slice(0, 17) + "…"
          : branch.label;
      return `<path d="M${x - 112} 180 C${x - 38} 180 ${x - 32} ${y} ${x} ${y} C${x + 52} ${y} ${x + 76} ${y} ${x + 118} ${y + (y < 180 ? -16 : 16)}" fill="none" stroke="${color}" stroke-width="${branch.status === "PRUNED" ? 2 : 3}" ${dash} stroke-linecap="round" />
        <circle cx="${x}" cy="${y}" r="7" fill="${branch.status === "PRUNED" ? "#e0cda4" : "#b54a2c"}" stroke="${branch.status === "PRUNED" ? "rgba(10,28,44,.45)" : "#d5a041"}" stroke-width="1.5" />
        <text x="${x}" y="${labelY}" text-anchor="middle" fill="${labelColor}" font-family="IBM Plex Mono, monospace" font-weight="600" font-size="9" letter-spacing="0.04em">${escapeHTML(labelText)}</text>`;
    })
    .join("");

  map.innerHTML = `${prime}${routes}`;
}

function renderPicker() {
  picker.innerHTML = branches
    .map(
      (
        branch,
      ) => `<button class="branch-choice ${branch.status === "PRUNED" ? "pruned" : ""} ${branch.id === selectedID ? "selected" : ""}" type="button" data-branch-id="${branch.id}">
        <span>${escapeHTML(branch.origin)} · ${escapeHTML(branch.severity)}</span>
        <strong>${escapeHTML(branch.label)}</strong>
        <small>${branch.status === "PRUNED" ? "Pruned" : "Review branch →"}</small>
      </button>`,
    )
    .join("");

  picker.querySelectorAll("[data-branch-id]").forEach((button) => {
    button.addEventListener("click", () =>
      selectBranch(button.dataset.branchId),
    );
  });
}

function selectBranch(id) {
  selectedID = id;
  const branch = branches.find((item) => item.id === id);
  const pruned = branch.status === "PRUNED";

  detail.innerHTML = `<p class="system-label">${escapeHTML(branch.id)} · ${escapeHTML(branch.detected_at)} · ${escapeHTML(branch.severity)}</p>
    <h2>${escapeHTML(branch.label)}</h2>
    <p><strong>${escapeHTML(branch.origin)}</strong><br />${escapeHTML(branch.description)}</p>`;
  pruneButton.disabled = pruned;
  pruneButton.innerHTML = pruned
    ? "Branch already pruned"
    : `Prune ${escapeHTML(branch.id)} <span>→</span>`;
  pruneResult.textContent = pruned
    ? "This branch has already been returned to the prime sequence."
    : "";
  pruneResult.className = "action-result";
  renderPicker();
}

async function pruneSelected() {
  if (!selectedID) return;

  pruneButton.disabled = true;
  pruneButton.textContent = "Pruning branch…";
  try {
    const response = await fetch(`/api/bureau/timeline/${selectedID}/prune`, {
      method: "POST",
    });
    const branch = await response.json();
    if (!response.ok) throw new Error(branch.error || "Pruning failed.");

    branches = branches.map((item) => (item.id === branch.id ? branch : item));
    selectBranch(branch.id);
    renderMap();
    pruneResult.textContent = `${branch.id} is now marked pruned.`;
    pruneResult.className = "action-result success";
  } catch (error) {
    pruneResult.textContent = error.message;
    pruneResult.className = "action-result";
    pruneButton.disabled = false;
  }
}

pruneButton.addEventListener("click", pruneSelected);

fetch("/api/bureau/timeline")
  .then((response) => {
    if (!response.ok) throw new Error("Timeline unavailable.");
    return response.json();
  })
  .then((data) => {
    branches = data;
    renderMap();
    renderPicker();
  })
  .catch(() => {
    branchCount.textContent = "TIMELINE UPLINK OFFLINE";
  });
