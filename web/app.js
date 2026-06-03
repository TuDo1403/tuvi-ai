const form = document.querySelector("#chart-form");
const boardEl = document.querySelector("#board");
const detailEl = document.querySelector("#detail");
const statusEl = document.querySelector("#status");
const apiInput = document.querySelector("#api-base");

apiInput.value = new URLSearchParams(location.search).get("api") || localStorage.getItem("tuvi.api") || "";

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const data = new FormData(form);
  const apiBase = String(data.get("api_base") || "").replace(/\/$/, "");
  localStorage.setItem("tuvi.api", apiBase);
  const payload = {
    calendar: data.get("calendar"),
    day: Number(data.get("day")),
    month: Number(data.get("month")),
    year: Number(data.get("year")),
    hour: Number(data.get("hour")),
    minute: 0,
    male: data.get("male") === "on",
  };

  statusEl.textContent = "Building chart...";
  try {
    const response = await fetch(`${apiBase}/v1/charts`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    const body = await response.json();
    if (!response.ok) throw new Error(body?.error?.message || "Chart request failed");
    renderBoard(body.board);
    statusEl.textContent = `Chart ${body.id.slice(0, 12)} built.`;
  } catch (error) {
    statusEl.textContent = error.message;
  }
});

function renderBoard(board) {
  boardEl.replaceChildren();
  const center = document.createElement("section");
  center.className = "center";
  center.innerHTML = `
    <div>
      <h2>${board.center.bureau || "Tử Vi"}</h2>
      <p class="meta">${board.center.year_stem} ${board.center.year_branch} · ${board.center.gender}<br>
      ${board.center.polarity} · ${board.center.direction}<br>
      Lunar ${board.center.lunar_day}/${board.center.lunar_month} · Hour ${board.center.hour_branch}</p>
    </div>`;
  boardEl.append(center);

  board.cells.forEach((cell) => {
    const el = document.createElement("button");
    el.type = "button";
    el.className = "cell";
    el.dataset.branch = cell.branch_id;
    el.style.gridRow = String(cell.grid.row + 1);
    el.style.gridColumn = String(cell.grid.col + 1);
    el.innerHTML = `
      <div class="cell-head">
        <span class="branch">${cell.branch}</span>
        <span class="role">${cell.role}</span>
      </div>
      <div class="sub">${cell.stem} · ${cell.element || "-"} · ${cell.major_age || "-"}${cell.is_body_seat ? " · <span class='body-badge'>Thân</span>" : ""}</div>
      <div class="stars">${cell.stars.slice(0, 12).map(renderStar).join("")}</div>`;
    el.addEventListener("click", () => focusCell(board, cell));
    boardEl.append(el);
  });

  const self = board.cells.find((cell) => cell.role === "Mệnh") || board.cells[0];
  focusCell(board, self);
}

function renderStar(star) {
  const brightness = star.brightness ? ` <strong>${star.brightness}</strong>` : "";
  return `<span class="star ${star.class}">${star.prefix || ""}${star.name}${brightness}</span>`;
}

function focusCell(board, cell) {
  const selected = Number(cell.branch_id);
  const viewing = new Set([selected, addBranch(selected, 4), addBranch(selected, -4)]);
  const opposition = addBranch(selected, 6);
  document.querySelectorAll(".cell").forEach((el) => {
    const branch = Number(el.dataset.branch);
    el.classList.toggle("selected", branch === selected);
    el.classList.toggle("viewing", viewing.has(branch));
    el.classList.toggle("opposition", branch === opposition);
  });

  detailEl.innerHTML = `
    <h2>${cell.role} tại ${cell.branch}</h2>
    <p>${cell.stem} · ${cell.element || "unknown"} · đại hạn ${cell.major_age || "-"}. ${cell.is_body_seat ? "Thân cư here." : ""}</p>
    <div class="detail-stars">${cell.stars.map((star) => `<span class="star ${star.class}">${star.name}${star.brightness ? ` (${star.brightness})` : ""}</span>`).join("")}</div>`;
}

function addBranch(branch, delta) {
  return ((branch + delta) % 12 + 12) % 12;
}

window.renderBoard = renderBoard;
