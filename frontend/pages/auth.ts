import { login, requestPassword } from "../lib/api/session.js";
import { setToken } from "../lib/api/base.js";
import { find, formValue, notice, submit } from "../lib/dom.js";
import { navigate } from "../lib/navigation.js";

export function mountAuth(reset: boolean): void {
  const form = find<HTMLFormElement>("#auth-form");
  const status = find<HTMLElement>("#auth-status");
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    void submit(form, status, async () => {
      const username = formValue(form, "username");
      const password = String(new FormData(form).get("password") ?? "");
      if (reset) {
        const confirmation = String(new FormData(form).get("confirmation") ?? "");
        if (password !== confirmation) {
          throw new Error("The passwords do not match.");
        }
        await requestPassword(username, password);
        form.reset();
        notice(status, "Request sent. A superadmin must approve your new password.", "success");
      } else {
        const result = await login(username, password);
        setToken(result.token);
        await navigate("/users/profile.html");
      }
    });
  });
}
