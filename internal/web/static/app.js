// Calculations stay on the server. These hooks keep live form errors accessible
// and explain request failures without replacing the user's current inputs.
(() => {
  function updateFieldErrors() {
    document.querySelectorAll("#display-form [name]").forEach((field) => {
      const error = document.getElementById(`error-${field.name}`);
      if (error && error.textContent.trim()) {
        field.setAttribute("aria-invalid", "true");
      } else {
        field.removeAttribute("aria-invalid");
      }
    });
  }

  document.addEventListener("htmx:afterSettle", updateFieldErrors);
  document.addEventListener("htmx:beforeRequest", () => {
    const error = document.getElementById("request-error");
    if (error) error.hidden = true;
  });
  for (const event of ["htmx:responseError", "htmx:sendError", "htmx:timeout"]) {
    document.addEventListener(event, () => {
      const error = document.getElementById("request-error");
      if (error) error.hidden = false;
    });
  }
  updateFieldErrors();
})();
