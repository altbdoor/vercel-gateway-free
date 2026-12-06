/** @param {Date} value */
const dateFmt = (value) => {
  return value.toLocaleDateString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
};

const updated = document.querySelector(".updated time");
if (updated?.dateTime) {
  updated.textContent = new Date(updated.dateTime).toLocaleString(undefined, {
    day: "numeric",
    month: "short",
    year: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

const numberFmt = new Intl.NumberFormat();

/** @type {Number} value */
const decimalsFmt = (value) => {
  return value.toLocaleString(undefined, {
    minimumFractionDigits: 4,
    maximumFractionDigits: 4,
  });
};

// keep a sort active on every column click
DataTable.defaults.column.orderSequence = ["asc", "desc"];

new DataTable("#models", {
  paging: false,
  // info: false,
  order: [[4, "desc"]],
  columnDefs: [
    {
      targets: ".col-model",
      searchable: true,
    },
    {
      targets: "_all",
      searchable: false,
    },
    {
      targets: ".col-input",
      render: (data, type) => {
        const value = Number(String(data).trim());
        if (type !== "display") {
          return value;
        }

        return decimalsFmt(value);
      },
      /** @param {HTMLTableColElement} td */
      createdCell: (td) => {
        const cached = Number(td.dataset.cached);
        if (cached) {
          td.insertAdjacentHTML(
            "beforeend",
            [`<br />`, `<small>Cached: ${decimalsFmt(cached)}</small>`].join(""),
          );
        }
      },
    },
    {
      targets: ".col-output",
      render: (data, type) => {
        const value = Number(String(data).trim());
        if (type !== "display") {
          return value;
        }

        return decimalsFmt(value);
      },
    },
    {
      targets: ".col-context",
      render: (data, type) => {
        const value = Number(String(data).trim());
        return type === "display" ? numberFmt.format(value) : value;
      },
    },
    {
      targets: ".col-release",
      render: (data, type) => {
        const value = new Date(String(data).trim());
        return type === "display" ? dateFmt(value) : value;
      },
    },
  ],
});
