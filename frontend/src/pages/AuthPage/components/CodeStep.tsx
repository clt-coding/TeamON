import { useEffect, useState, type FormEvent } from "react";
import type { AuthResponse } from "../../../lib/api";
import { startEmailAuth, verifyEmailCode } from "../../../lib/api";
import { useTranslation, type TranslationKey } from "../../../i18n";
import { authErrorKey } from "../authErrors";
import { validateCode } from "../validation";
import styles from "../AuthPage.module.css";
import { describedBy } from "./describedBy";
import { Field } from "./Field";

/** Seconds before another code can be requested (backend ResendCooldown). */
export const RESEND_COOLDOWN = 60;

export function CodeStep({
  email,
  onVerified,
  onChangeEmail,
}: {
  email: string;
  onVerified: (res: AuthResponse) => void;
  onChangeEmail: () => void;
}) {
  const { t, language } = useTranslation();
  const [code, setCode] = useState("");
  const [error, setError] = useState<TranslationKey>();
  const [pending, setPending] = useState(false);
  const [cooldown, setCooldown] = useState(RESEND_COOLDOWN);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = setTimeout(() => setCooldown((seconds) => seconds - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const invalid = validateCode(code);
    setError(invalid);
    if (invalid) return;

    setPending(true);
    try {
      onVerified(await verifyEmailCode(email, code.trim()));
    } catch (err) {
      setError(authErrorKey(err));
      setPending(false);
    }
  }

  async function resend() {
    setError(undefined);
    try {
      await startEmailAuth(email, language);
      setCooldown(RESEND_COOLDOWN);
    } catch (err) {
      setError(authErrorKey(err));
    }
  }

  const errorText = error && t(error);

  return (
    <form className={styles.form} onSubmit={handleSubmit} noValidate>
      <p className={styles.lead}>
        {t("auth.codeSentTo")} <strong>{email}</strong>. {t("auth.codeSentHint")}
      </p>

      <Field id="code" label={t("auth.code")} error={errorText}>
        <input
          id="code"
          className={styles.codeInput}
          type="text"
          inputMode="numeric"
          autoComplete="one-time-code"
          maxLength={6}
          value={code}
          onChange={(event) => {
            setCode(event.target.value.replace(/\D/g, ""));
            setError(undefined);
          }}
          {...describedBy("code", undefined, errorText)}
        />
      </Field>

      <button type="submit" className={styles.submitButton} disabled={pending}>
        {t("auth.verify")}
      </button>

      <div className={styles.linkRow}>
        <button type="button" className={styles.linkButton} onClick={onChangeEmail}>
          {t("auth.changeEmail")}
        </button>
        <button type="button" className={styles.linkButton} onClick={resend} disabled={cooldown > 0}>
          {cooldown > 0 ? t("auth.resendIn", { seconds: cooldown }) : t("auth.resend")}
        </button>
      </div>
    </form>
  );
}
