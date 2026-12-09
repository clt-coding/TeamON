import { useState, type FormEvent } from "react";
import { useTranslation, type TranslationKey } from "../../../i18n";
import { startEmailAuth } from "../../../lib/api";
import { authErrorKey } from "../authErrors";
import { validateEmail } from "../validation";
import styles from "../AuthPage.module.css";
import { describedBy } from "./describedBy";
import { Field } from "./Field";

export function EmailStep({
  initialEmail,
  onCodeSent,
  onUsePassword,
}: {
  initialEmail: string;
  onCodeSent: (email: string) => void;
  onUsePassword: (email: string) => void;
}) {
  const { t, language } = useTranslation();
  const [email, setEmail] = useState(initialEmail);
  const [error, setError] = useState<TranslationKey>();
  const [pending, setPending] = useState(false);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const invalid = validateEmail(email);
    setError(invalid);
    if (invalid) return;

    setPending(true);
    try {
      const normalized = email.trim().toLowerCase();
      await startEmailAuth(normalized, language);
      onCodeSent(normalized);
    } catch (err) {
      setError(authErrorKey(err));
      setPending(false);
    }
  }

  const errorText = error && t(error);

  return (
    <form className={styles.form} onSubmit={handleSubmit} noValidate>
      <Field id="email" label={t("auth.email")} hint={t("auth.emailHint")} error={errorText}>
        <input
          id="email"
          type="email"
          autoComplete="email"
          value={email}
          onChange={(event) => {
            setEmail(event.target.value);
            setError(undefined);
          }}
          {...describedBy("email", t("auth.emailHint"), errorText)}
        />
      </Field>

      <button type="submit" className={styles.submitButton} disabled={pending}>
        {t("auth.sendCode")}
      </button>

      <div className={styles.linkRow}>
        <button type="button" className={styles.linkButton} onClick={() => onUsePassword(email.trim())}>
          {t("auth.usePassword")}
        </button>
      </div>
    </form>
  );
}
