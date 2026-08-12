const select = document.getElementById("destination-select");
const form = document.getElementById("booking-form");
const result = document.getElementById("booking-result");

async function loadBookingDestinations() {
  const response = await fetch("/api/destinations");
  const destinations = await response.json();
  select.innerHTML = destinations
    .map(
      (d) =>
        `<option value="${d.id}" ${d.status === "Sold Out" ? "disabled" : ""}>${d.name} · ${d.era} · ${d.price} · ${d.status}</option>`,
    )
    .join("");
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  result.className = "booking-result";
  result.textContent = "Requesting route clearance…";
  const payload = Object.fromEntries(new FormData(form));
  payload.travelers = Number(payload.travelers);
  if (payload.travel_date) {
    const [y, m, d] = payload.travel_date.split("-");
    payload.travel_date = `${d}/${m}/${y}`;
  }
  try {
    const response = await fetch("/api/book", {
      method: "POST",
      headers: { 
        "Content-Type": "application/json" 
      },
      body: JSON.stringify(payload),
    });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || "Booking failed.");
    result.textContent = `Booked ${data.destination}. Confirmation ${data.confirmation} — ${data.status}.`;
    form.reset();
  } catch (error) {
    result.className = "booking-result error";
    result.textContent = error.message;
  }
});
loadBookingDestinations().catch(() => {
  select.innerHTML = "<option>Departure board offline</option>";
});
