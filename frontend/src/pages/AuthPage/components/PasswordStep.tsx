import { useState, type FormEvent } from "react";
import type { AuthResponse } from "../../../lib/api";
import { loginWithPassword } from "../../../lib/api";
import { useTranslation, type TranslationKey } from "../../../i18n";
import { authErrorKey } from "../authErrors";
import { validateEmail } from "../validation";
import styles from "../AuthPage.module.css";
import { describedBy } from "./describedBy";
import { Field } from "./Field";

/** Backup sign-in with email + password, for users who set a password. */
export function PasswordStep({
  initialEmail,
  onSignedIn,
  onUseCode,
}: {
  initialEmail: string;
  onSignedIn: (res: AuthResponse) => void;
  onUseCode: (email: string) => void;
}) {
  const { t } = useTranslation();
  const [email, setEmail] = useState(initialEmail);
  const [password, setPassword] = useState("");
  const [errors, setErrors] = useState<{ email?: TranslationKey; password?: TranslationKey }>({});
  const [formError, setFormError] = useState<TranslationKey>();
  const [pending, setPending] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const next = {
      email: validateEmail(email),
      password: password ? undefined : ("auth.error.passwordRequired" as const),
    };
    setErrors(next);
    setFormError(undefined);
    if (next.email || next.password) return;

    setPending(true);
    try {
      onSignedIn(await loginWithPassword(email.trim().toLowerCase(), password));
    } catch (err) {
      setFormError(authErrorKey(err));
      setPending(false);
    }
  }

  const emailError = errors.email && t(errors.email);
  const passwordError = errors.password && t(errors.password);

  return (
    <form className={styles.form} onSubmit={handleSubmit} noValidate>
      {formError && (
        <p className={styles.formError} role="alert">
          {t(formError)}
        </p>
      )}

      <Field id="login-email" label={t("auth.email")} error={emailError}>
        <input
          id="login-email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(event) => {
            setEmail(event.target.value);
            setErrors((prev) => ({ ...prev, email: undefined }));
          }}
          {...describedBy("login-email", undefined, emailError)}
        />
      </Field>

      <Field id="login-password" label={t("auth.password")} error={passwordError}>
        <input
          id="login-password"
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(event) => {
            setPassword(event.target.value);
            setErrors((prev) => ({ ...prev, password: undefined }));
          }}
          {...describedBy("login-password", undefined, passwordError)}
        />
      </Field>

      <button type="submit" className={styles.submitButton} disabled={pending}>
        {t("auth.signIn")}
      </button>

      <div className={styles.linkRow}>
        <button type="button" className={styles.linkButton} onClick={() => onUseCode(email.trim())}>
          {t("auth.useCode")}
        </button>
      </div>
    </form>
  );
}
