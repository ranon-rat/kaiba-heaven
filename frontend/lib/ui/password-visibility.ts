import { element } from "../dom.js";

export function setupPasswordVisibility(root: ParentNode): void {
  for (const input of root.querySelectorAll<HTMLInputElement>('input[type="password"]')) {
    if (input.closest(".password-control")) continue;
    const wrapper = element("span", "password-control");
    const toggle = element("button", "text-button password-toggle");
    toggle.type = "button";
    if (!input.id) input.id = `password-${crypto.randomUUID()}`;
    toggle.setAttribute("aria-controls", input.id);
    const update = (visible: boolean): void => {
      input.type = visible ? "text" : "password";
      toggle.textContent = visible ? "Hide" : "Show";
      toggle.setAttribute("aria-label", visible ? "Hide password" : "Show password");
      toggle.setAttribute("aria-pressed", String(visible));
    };
    update(false);
    toggle.addEventListener("click", (event) => {
      event.preventDefault();
      update(input.type === "password");
    });
    input.form?.addEventListener("reset", () => update(false));
    input.before(wrapper);
    wrapper.append(input, toggle);
  }
}
