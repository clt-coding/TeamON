import { useState } from "react";
import { Link, Navigate, useNavigate } from "react-router";
import { useAuth } from "../../context/AuthContext";
import { useTranslation, type TranslationKey } from "../../i18n";
import type { AuthResponse } from "../../lib/api";
import { ROUTES } from "../../routes";
import { CodeStep } from "./components/CodeStep";
import { EmailStep } from "./components/EmailStep";
import { PasswordStep } from "./components/PasswordStep";
import { ProfileStep } from "./components/ProfileStep";
import styles from "./AuthPage.module.css";

type Step = "email" | "code" | "password";

const HEADINGS: Record<"start" | "profile", [TranslationKey, TranslationKey, TranslationKey]> = {
  start: ["auth.title", "auth.titleAccent", "auth.lead"],
  profile: ["auth.profileTitle", "auth.profileTitleAccent", "auth.profileLead"],
};

/**
 * One page for sign-up and sign-in: the email code signs in an existing
 * account or creates a new one; a password is a backup way in. A verified
 * user who hasn't finished signing up gets the profile step.
 */
export function AuthPage() {
  const { t } = useTranslation();
  const navigate = useNavigate();
  const { user, signIn } = useAuth();
  const [step, setStep] = useState<Step>("email");
  const [email, setEmail] = useState("");

  if (user?.registrationComplete) return <Navigate to={ROUTES.dashboard} replace />;

  const showProfile = user !== null;
  const [title, accent, lead] = HEADINGS[showProfile ? "profile" : "start"];

  // The page re-renders from the new user: dashboard or profile step.
  const handleSignedIn = (res: AuthResponse) => signIn(res);

  return (
    <main className={styles.page}>
      <div className={styles.backgroundOrb} />

      <div className={styles.container}>
        <Link to={ROUTES.home} className={styles.backLink}>
          {t("auth.back")}
        </Link>

        <header className={styles.heading}>
          <span className={styles.eyebrow}>TEAMON COMMUNITY</span>
          <h1>
            {t(title)} <span>{t(accent)}</span>
          </h1>
          <p>{t(lead)}</p>
        </header>

        {showProfile ? (
          <ProfileStep onDone={() => navigate(ROUTES.dashboard)} />
        ) : step === "code" ? (
          <CodeStep email={email} onVerified={handleSignedIn} onChangeEmail={() => setStep("email")} />
        ) : step === "password" ? (
          <PasswordStep
            initialEmail={email}
            onSignedIn={handleSignedIn}
            onUseCode={(value) => {
              setEmail(value);
              setStep("email");
            }}
          />
        ) : (
          <EmailStep
            initialEmail={email}
            onCodeSent={(value) => {
              setEmail(value);
              setStep("code");
            }}
            onUsePassword={(value) => {
              setEmail(value);
              setStep("password");
            }}
          />
        )}
      </div>
    </main>
  );
}
