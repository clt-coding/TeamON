import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from "react";
import { Button } from "../../../../components/ui/Button";
import { describedBy, Field } from "../../../../components/ui/Field";
import { Icon } from "../../../../components/ui/Icon";
import { SearchSelect } from "../../../../components/ui/SearchSelect";
import { COUNTRY_CODES } from "../../../../data/countries";
import { languageName, SPOKEN_LANGUAGES } from "../../../../data/spokenLanguages";
import { countryName, useTranslation, type TranslationKey } from "../../../../i18n";
import { PhotoError, PHOTO_TYPES, resizeToDataUrl } from "../../../../lib/image";
import { PLACEHOLDER_AVATAR, type PlayerEdits } from "../../../../lib/profile";
import type { Player } from "../../../../types";
import { editsFromForm, formFromPlayer } from "./form";
import { RankSelect } from "./RankSelect";
import { RolePicker } from "./RolePicker";
import {
  hasDivisions,
  MAX_BIO_LENGTH,
  validateEditProfile,
  type EditProfileErrors,
  type EditProfileForm,
} from "./validation";
import { cx } from "../../../../utils/cx";
import styles from "./EditProfileModal.module.css";

export interface EditProfileModalProps {
  player: Player;
  onSave: (edits: PlayerEdits) => void;
  /** Closes without saving: Cancel, Esc, the close button or a backdrop click. */
  onCancel: () => void;
}

const PHOTO_ERRORS: Record<PhotoError["code"], TranslationKey> = {
  type: "profile.editModal.error.photoType",
  size: "profile.editModal.error.photoSize",
  read: "profile.editModal.error.photoRead",
};

const ROMAN = ["I", "II", "III", "IV"];

export function EditProfileModal({ player, onSave, onCancel }: EditProfileModalProps) {
  const { t, language } = useTranslation();
  const [form, setForm] = useState(() => formFromPlayer(player));
  const [errors, setErrors] = useState<EditProfileErrors>({});
  const [photoError, setPhotoError] = useState<TranslationKey>();
  const fileRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      // An open dropdown handles Esc itself and marks it with preventDefault.
      if (event.key === "Escape" && !event.defaultPrevented) onCancel();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [onCancel]);

  function update<K extends keyof EditProfileForm>(field: K, value: EditProfileForm[K]) {
    setForm((prev) => ({ ...prev, [field]: value }));
    setErrors((prev) => ({ ...prev, [field]: undefined }));
  }

  async function handlePhoto(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) return;
    setPhotoError(undefined);
    try {
      update("image", await resizeToDataUrl(file));
    } catch (err) {
      setPhotoError(PHOTO_ERRORS[err instanceof PhotoError ? err.code : "read"]);
    }
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validateEditProfile(form);
    setErrors(validation);
    if (Object.keys(validation).length > 0) return;
    onSave(editsFromForm(form));
  }

  const error = (field: keyof EditProfileForm) => (errors[field] ? t(errors[field]) : undefined);
  const byName = (a: { label: string }, b: { label: string }) => a.label.localeCompare(b.label, language);
  const languageOptions = SPOKEN_LANGUAGES.map((code) => ({ value: code, label: languageName(code, language) })).sort(byName);
  const countryOptions = COUNTRY_CODES.map((code) => ({ value: code, label: countryName(code, language) })).sort(byName);
  const bioLength = [...form.bio].length;
  const hasPhoto = form.image !== PLACEHOLDER_AVATAR;

  return (
    <div className={styles.backdrop} onMouseDown={onCancel} data-testid="modal-backdrop">
      <section
        className={styles.modal}
        onMouseDown={(event) => event.stopPropagation()}
        aria-modal="true"
        role="dialog"
        aria-labelledby="edit-profile-title"
      >
        <button type="button" className={styles.close} onClick={onCancel} aria-label={t("modal.close")}>
          <Icon name="close" />
        </button>

        <aside className={styles.photo}>
          <img src={form.image} alt={t("profile.editModal.photoPreview")} />
          <div className={styles.photoActions}>
            <input
              ref={fileRef}
              id="edit-photo"
              type="file"
              accept={PHOTO_TYPES.join(",")}
              className={styles.fileInput}
              onChange={handlePhoto}
              aria-label={t("profile.editModal.photoChange")}
              {...describedBy("edit-photo", t("profile.editModal.photoHint"), photoError && t(photoError))}
            />
            <Button variant="secondary" onClick={() => fileRef.current?.click()}>
              {t("profile.editModal.photoChange")}
            </Button>
            {hasPhoto && (
              <button type="button" className={styles.linkButton} onClick={() => update("image", PLACEHOLDER_AVATAR)}>
                {t("profile.editModal.photoRemove")}
              </button>
            )}
            <small id="edit-photo-hint">{t("profile.editModal.photoHint")}</small>
            {photoError && (
              <span id="edit-photo-error" className={styles.error} role="alert">
                {t(photoError)}
              </span>
            )}
          </div>
        </aside>

        <form className={styles.content} onSubmit={handleSubmit} noValidate>
          <span className="kicker">{t("profile.editModal.kicker")}</span>
          <h2 id="edit-profile-title">{t("profile.editModal.title")}</h2>

          <fieldset className={styles.section}>
            <legend>{t("profile.aboutTitle")}</legend>

            <div className={styles.twoColumns}>
              <Field id="edit-username" label={t("profile.editModal.nickname")} hint={t("profile.editModal.nicknameHint")} error={error("username")}>
                <input
                  id="edit-username"
                  value={form.username}
                  maxLength={32}
                  autoComplete="username"
                  onChange={(event) => update("username", event.target.value)}
                  {...describedBy("edit-username", t("profile.editModal.nicknameHint"), error("username"))}
                />
              </Field>
              <Field id="edit-age" label={t("profile.editModal.age")} error={error("age")}>
                <input
                  id="edit-age"
                  type="number"
                  inputMode="numeric"
                  min={13}
                  max={100}
                  value={form.age}
                  onChange={(event) => update("age", event.target.value)}
                  {...describedBy("edit-age", undefined, error("age"))}
                />
              </Field>
            </div>

            <div className={styles.twoColumns}>
              <Field id="edit-country" label={t("profile.editModal.country")}>
                <SearchSelect
                  id="edit-country"
                  options={countryOptions}
                  value={form.country}
                  onChange={(value) => update("country", value)}
                  placeholder={t("profile.editModal.countryPlaceholder")}
                  searchLabel={t("profile.editModal.search")}
                  noResults={t("profile.editModal.noResults")}
                />
              </Field>
              <Field id="edit-languages" label={t("profile.editModal.languages")} error={error("languages")}>
                <SearchSelect
                  id="edit-languages"
                  multiple
                  options={languageOptions}
                  value={form.languages}
                  onChange={(value) => update("languages", value)}
                  placeholder={t("profile.editModal.languagesPlaceholder")}
                  searchLabel={t("profile.editModal.search")}
                  noResults={t("profile.editModal.noResults")}
                  countLabel={(count) => t("profile.editModal.selectedCount", { count })}
                  invalid={Boolean(errors.languages)}
                  describedBy={errors.languages ? "edit-languages-error" : undefined}
                />
              </Field>
            </div>

            <Field
              id="edit-bio"
              label={t("profile.bio")}
              hint={t("profile.editModal.bioCount", { count: bioLength, max: MAX_BIO_LENGTH })}
              error={error("bio")}
            >
              <textarea
                id="edit-bio"
                value={form.bio}
                rows={4}
                onChange={(event) => update("bio", event.target.value)}
                {...describedBy("edit-bio", t("profile.editModal.bioCount", { count: bioLength, max: MAX_BIO_LENGTH }), error("bio"))}
              />
            </Field>
          </fieldset>

          <fieldset className={styles.section}>
            <legend>League of Legends</legend>

            <div className={styles.group}>
              <span id="edit-roles-label" className={styles.groupLabel}>
                {t("profile.editModal.roles")}
              </span>
              <small id="edit-roles-hint" className={styles.hint}>
                {t("profile.editModal.rolesHint")}
              </small>
              <RolePicker
                value={form.positions}
                onChange={(value) => update("positions", value)}
                labelledBy="edit-roles-label"
                describedBy={errors.positions ? "edit-roles-hint edit-roles-error" : "edit-roles-hint"}
                fillLabel="Fill"
              />
              {errors.positions && (
                <span id="edit-roles-error" className={styles.error} role="alert">
                  {t(errors.positions)}
                </span>
              )}
            </div>

            <div className={styles.twoColumns}>
              <Field id="edit-rank" label={t("profile.editModal.rank")}>
                <RankSelect
                  id="edit-rank"
                  value={form.rankTier}
                  onChange={(tier) => {
                    update("rankTier", tier);
                    if (!hasDivisions(tier)) update("rankDivision", "");
                  }}
                  unrankedLabel={t("profile.editModal.unranked")}
                />
              </Field>

              {hasDivisions(form.rankTier) && (
                <Field id="edit-division" label={t("profile.editModal.division")} error={error("rankDivision")}>
                  <select
                    id="edit-division"
                    value={form.rankDivision}
                    onChange={(event) => update("rankDivision", event.target.value)}
                    {...describedBy("edit-division", undefined, error("rankDivision"))}
                  >
                    <option value="">{t("profile.editModal.divisionPlaceholder")}</option>
                    {ROMAN.map((roman, index) => (
                      <option key={roman} value={String(index + 1)}>
                        {roman}
                      </option>
                    ))}
                  </select>
                </Field>
              )}
            </div>

            <div className={styles.group} role="radiogroup" aria-labelledby="edit-voice-label">
              <span id="edit-voice-label" className={styles.groupLabel}>
                {t("profile.editModal.voiceChat")}
              </span>
              <div className={styles.yesNo}>
                {[true, false].map((answer) => (
                  <label key={String(answer)} className={cx(form.voiceChat === answer && styles.selected)}>
                    <input
                      type="radio"
                      name="edit-voice-chat"
                      checked={form.voiceChat === answer}
                      onChange={() => update("voiceChat", answer)}
                    />
                    {answer ? t("profile.yes") : t("profile.no")}
                  </label>
                ))}
              </div>
            </div>
          </fieldset>

          <div className={styles.actions}>
            <Button type="submit" className={styles.primaryAction}>
              {t("profile.editModal.save")}
            </Button>
            <Button variant="secondary" onClick={onCancel}>
              {t("profile.editModal.cancel")}
            </Button>
          </div>
        </form>
      </section>
    </div>
  );
}
