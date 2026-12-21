import { PROFILE_LIMITS } from "../../../lib/api";
import { useState, type FormEvent } from "react";
import { useAuth } from "../../../context/AuthContext";
import { COUNTRY_CODES } from "../../../data/countries";
import { SearchSelect } from "../../../components/ui/SearchSelect";
import { spokenLanguageOptions } from "../../../data/spokenLanguages";
import { countryName, useTranslation, type TranslationKey } from "../../../i18n";
import { apiErrorCode, authErrorKey } from "../authErrors";
import { validateProfile, type FormErrors, type ProfileFormData } from "../validation";
import styles from "../AuthPage.module.css";
import { describedBy, Field } from "../../../components/ui/Field";

const initialForm: ProfileFormData = {
  username: "",
  password: "",
  repeatPassword: "",
  discordTag: "",
  age: "",
  country: "",
  languages: [],
};

// API errors that belong to one field rather than the whole form.
const FIELD_OF_API_ERROR: Record<string, keyof ProfileFormData> = {
  username_taken: "username",
  invalid_username: "username",
  weak_password: "password",
  password_mismatch: "repeatPassword",
};

/** Last sign-up step for a verified email: account + player profile. */
export function ProfileStep({ onDone }: { onDone: () => void }) {
  const { t, language } = useTranslation();
  const { completeRegistration } = useAuth();
  const [form, setForm] = useState(initialForm);
  const [errors, setErrors] = useState<FormErrors<ProfileFormData>>({});
  const [formError, setFormError] = useState<TranslationKey>();
  const [pending, setPending] = useState(false);

  function update<K extends keyof ProfileFormData>(field: K, value: ProfileFormData[K]) {
    setForm((prev) => ({ ...prev, [field]: value }));
    setErrors((prev) => ({ ...prev, [field]: undefined }));
  }

  const byName = (a: { label: string }, b: { label: string }) => a.label.localeCompare(b.label, language);
  const countryOptions = COUNTRY_CODES.map((code) => ({ value: code, label: countryName(code, language) })).sort(byName);
  const languageOptions = spokenLanguageOptions(language);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validateProfile(form);
    setErrors(validation);
    setFormError(undefined);
    if (Object.keys(validation).length > 0) return;

    setPending(true);
    try {
      await completeRegistration(
        {
          username: form.username.trim(),
          password: form.password,
          passwordConfirm: form.repeatPassword,
        },
        {
          discordTag: form.discordTag.trim(),
          age: Number(form.age),
          country: form.country,
          languages: form.languages,
        },
      );
      onDone();
    } catch (err) {
      const field = FIELD_OF_API_ERROR[apiErrorCode(err) ?? ""];
      if (field) setErrors({ [field]: authErrorKey(err) });
      else setFormError(authErrorKey(err));
      setPending(false);
    }
  }

  const error = (field: keyof ProfileFormData) => {
    const key = errors[field];
    return key && t(key);
  };

  return (
    <form className={styles.form} onSubmit={handleSubmit} noValidate>
      {formError && (
        <p className={styles.formError} role="alert">
          {t(formError)}
        </p>
      )}

      <section className={styles.section}>
        <h2>{t("auth.sectionAccount")}</h2>

        <Field id="username" label={t("auth.username")} hint={t("auth.usernameHint")} error={error("username")}>
          <input
            id="username"
            type="text"
            autoComplete="username"
            value={form.username}
            onChange={(e) => update("username", e.target.value)}
            {...describedBy("username", t("auth.usernameHint"), error("username"))}
          />
        </Field>

        <div className={styles.twoColumns}>
          <Field id="password" label={t("auth.password")} hint={t("auth.passwordHint")} error={error("password")}>
            <input
              id="password"
              type="password"
              autoComplete="new-password"
              value={form.password}
              onChange={(e) => update("password", e.target.value)}
              {...describedBy("password", t("auth.passwordHint"), error("password"))}
            />
          </Field>

          <Field id="repeatPassword" label={t("auth.repeatPassword")} error={error("repeatPassword")}>
            <input
              id="repeatPassword"
              type="password"
              autoComplete="new-password"
              value={form.repeatPassword}
              onChange={(e) => update("repeatPassword", e.target.value)}
              {...describedBy("repeatPassword", undefined, error("repeatPassword"))}
            />
          </Field>
        </div>
      </section>

      <section className={styles.section}>
        <h2>{t("auth.sectionPlayer")}</h2>

        <Field id="discordTag" label={t("auth.discordTag")} hint={t("auth.discordHint")} error={error("discordTag")}>
          <input
            id="discordTag"
            type="text"
            placeholder={t("auth.discordPlaceholder")}
            value={form.discordTag}
            onChange={(e) => update("discordTag", e.target.value)}
            {...describedBy("discordTag", t("auth.discordHint"), error("discordTag"))}
          />
        </Field>

        <div className={styles.twoColumns}>
          <Field id="age" label={t("auth.age")} error={error("age")}>
            <input
              id="age"
              type="number"
              inputMode="numeric"
              min={13}
              max={100}
              value={form.age}
              onChange={(e) => update("age", e.target.value)}
              {...describedBy("age", undefined, error("age"))}
            />
          </Field>

          <Field id="country" label={t("auth.country")} error={error("country")}>
            <SearchSelect
              id="country"
              options={countryOptions}
              value={form.country}
              onChange={(value) => update("country", value)}
              placeholder={t("auth.chooseCountry")}
              searchLabel={t("auth.searchCountry")}
              noResults={t("auth.noResults")}
              invalid={Boolean(errors.country)}
              describedBy={errors.country ? "country-error" : undefined}
            />
          </Field>
        </div>

        <Field id="languages" label={t("auth.languages")} error={error("languages")}>
          <SearchSelect
            id="languages"
            multiple
            options={languageOptions}
            max={PROFILE_LIMITS.languages}
            maxMessage={t("profile.editModal.error.languagesTooMany")}
            value={form.languages}
            onChange={(value) => update("languages", value)}
            placeholder={t("auth.chooseLanguages")}
            searchLabel={t("auth.searchLanguage")}
            noResults={t("auth.noResults")}
            countLabel={(count) => t("auth.selectedCount", { count })}
            invalid={Boolean(errors.languages)}
            describedBy={errors.languages ? "languages-error" : undefined}
          />
        </Field>
      </section>

      <button type="submit" className={styles.submitButton} disabled={pending}>
        {t("auth.createAccount")}
      </button>
    </form>
  );
}
