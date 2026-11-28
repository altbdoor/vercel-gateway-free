const thousandFmt = new Intl.NumberFormat();

/** @type {Number} value */
const decimalsFmt = (value) => {
  return value.toLocaleString(undefined, {
    minimumFractionDigits: 4,
    maximumFractionDigits: 4,
  });
};

new DataTable("#models", {
  paging: false,
  info: false,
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
        return type === "display" ? thousandFmt.format(value) : value;
      },
    },
    {
      targets: ".col-release",
      render: (data, type) => {
        const value = new Date(String(data).trim());
        return type === "display" ? value.toLocaleDateString() : value;
      },
    },
  ],
});
