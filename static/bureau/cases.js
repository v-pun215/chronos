fetch("/api/bureau/cases")
  .then((response) => response.json())
  .then((cases) => {
    document.getElementById("case-count").textContent =
      `${cases.filter((item) => item.status === "Open").length} OPEN / ${cases.length} TOTAL`;
    document.getElementById("case-body").innerHTML = cases
      .map(
        (item) =>
          `<tr><td>${item.id}<small>${item.opened}</small></td><td>${item.era}</td><td>${item.divergence}</td><td><span class="case-severity severity-${item.severity.toUpperCase()}">${item.severity}</span></td><td>${item.agent}</td><td><span class="case-status status-${item.status.toUpperCase()}">${item.status}</span></td></tr>`,
      )
      .join("");
  });
