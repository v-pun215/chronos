function slug(s) {
  return s.replace(/\s+/g, "-");
}

async function loadDestinations() {
  const body = document.getElementById("board-body");
  if (!body) return;
  try {
    const res = await fetch("/api/destinations");
    const data = await res.json();
    body.innerHTML = data
      .map(
        (d, i) => `
      <div class="board-row" role="row" style="animation-delay:${i * 60}ms">
        <span class="dest-name" role="cell">${d.name}</span>
        <span class="dest-era" role="cell">${d.era}</span>
        <span class="dest-gate" role="cell">${d.gate}</span>
        <span role="cell"><span class="status-pill status-${slug(d.status)}">${d.status.toUpperCase()}</span></span>
        <span class="dest-price" role="cell">${d.price}</span>
      </div>
    `,
      )
      .join("");
  } catch (err) {
    body.innerHTML = `<div class="board-row"><span>Board offline — try again shortly.</span></div>`;
  }
}

async function loadTestimonials() {
  const row = document.getElementById("testimonial-row");
  if (!row) return;
  try {
    const res = await fetch("/api/testimonials");
    const data = await res.json();
    row.innerHTML = data
      .map(
        (t) => `
      <div class="ticket">
        <p class="ticket-quote">"${t.quote}"</p>
        <div class="ticket-meta">${t.name}<span>${t.trip}</span></div>
      </div>
    `,
      )
      .join("");
  } catch (err) {
    row.innerHTML = "";
  }
}

loadDestinations();
loadTestimonials();
