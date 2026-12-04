import { login, requestPassword } from "../lib/api/session.js";
import { setToken } from "../lib/api/base.js";
import { initializeKeys } from "../lib/crypto/session.js";
import { find, formValue, notice, submit } from "../lib/dom.js";
import { navigate } from "../lib/navigation.js";
import { pageSignal } from "../lib/page-signal.js";

export function mountAuth(reset: boolean): void {
  const form = find<HTMLFormElement>("#auth-form");
  const status = find<HTMLElement>("#auth-status");
  const signal = pageSignal();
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
        notice(status, "Verifying…");
        await requestPassword(username, password, signal);
        form.reset();
        notice(status, "Request sent. A superadmin must approve your new password.", "success");
      } else {
        notice(status, "Verifying…");
        const result = await login(username, password, signal);
        if (!form.isConnected || signal.aborted) {
          return;
        }
        setToken(result.token);
        try {
          await initializeKeys(password, result.key_info);
        } catch (error) {
          console.error("Could not initialize encryption keys.", error);
        }
        await navigate("/users/profile.html");
      }
    });
  });
}
