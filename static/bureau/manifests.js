function formatDate(val) {
  if (!val) return val;
  // yyyy-mm-dd → dd/mm/yyyy
  if (/^\d{4}-\d{2}-\d{2}$/.test(val)) {
    const [y, m, d] = val.split("-");
    return `${d}/${m}/${y}`;
  }
  return val;
}

fetch("/api/bookings")
  .then((response) => response.json())
  .then((bookings) => {
    document.getElementById("manifest-count").textContent =
      `${bookings.length} TRAVELERS ON RECORD`;
    document.getElementById("manifest-body").innerHTML = bookings
      .map(
        (item) =>
          `<tr><td>${item.confirmation}</td><td>${item.traveler}<small>${item.email}</small></td><td>${item.destination}<small>${item.era}</small></td><td>${formatDate(item.travel_date)}</td><td>${item.travelers}</td><td><span class="case-status review-${item.status.split(" ")[0].toUpperCase()}">${item.status}</span></td></tr>`,
      )
      .join("");
  });
