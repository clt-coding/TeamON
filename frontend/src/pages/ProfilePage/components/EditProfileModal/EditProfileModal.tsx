import { useEffect, useRef, useState, type ChangeEvent, type FormEvent } from "react";
import { Button } from "../../../../components/ui/Button";
import { describedBy, Field } from "../../../../components/ui/Field";
import { Icon } from "../../../../components/ui/Icon";
import { SearchSelect } from "../../../../components/ui/SearchSelect";
import { COUNTRY_CODES } from "../../../../data/countries";
import { spokenLanguageOptions } from "../../../../data/spokenLanguages";
import { countryName, useTranslation, type TranslationKey } from "../../../../i18n";
import { ApiError, AVATAR_LIMITS, PROFILE_LIMITS } from "../../../../lib/api";
import { PLACEHOLDER_AVATAR, type AvatarChange, type ProfileEdits } from "../../../../lib/profile";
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
  /** Saves to the API; throws an ApiError when it fails, so the form can show it. */
  onSave: (edits: ProfileEdits, avatar: AvatarChange) => Promise<void>;
  /** Closes without saving: Cancel, Esc, the close button or a backdrop click. */
  onCancel: () => void;
}

// API field (ApiError.field of "invalid_field") -> form field.
const FIELD_OF_API: Record<string, keyof EditProfileForm> = {
  age: "age",
  countryCode: "country",
  bio: "bio",
  languages: "languages",
  positions: "positions",
  rank: "rankDivision",
  rankDivision: "rankDivision",
};

const PHOTO_ERRORS: Record<string, TranslationKey> = {
  image_too_large: "profile.editModal.error.photoSize",
  unsupported_image: "profile.editModal.error.photoType",
};

const ROMAN = ["I", "II", "III", "IV"];

export function EditProfileModal({ player, onSave, onCancel }: EditProfileModalProps) {
  const { t, language } = useTranslation();
  const [form, setForm] = useState(() => formFromPlayer(player));
  const [errors, setErrors] = useState<EditProfileErrors>({});
  const [photoError, setPhotoError] = useState<TranslationKey>();
  const [formError, setFormError] = useState<TranslationKey>();
  const [avatar, setAvatar] = useState<AvatarChange>({ type: "keep" });
  const [preview, setPreview] = useState(player.image);
  const [pending, setPending] = useState(false);
  const fileRef = useRef<HTMLInputElement>(null);

  // Free the preview of a picked photo when it changes or the form closes.
  useEffect(() => {
    if (!preview.startsWith("blob:")) return;
    return () => URL.revokeObjectURL(preview);
  }, [preview]);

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

  function handlePhoto(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = "";
    if (!file) return;
    if (!(AVATAR_LIMITS.types as readonly string[]).includes(file.type)) {
      setPhotoError("profile.editModal.error.photoType");
      return;
    }
    if (file.size > AVATAR_LIMITS.maxBytes) {
      setPhotoError("profile.editModal.error.photoSize");
      return;
    }
    setPhotoError(undefined);
    setAvatar({ type: "upload", file });
    setPreview(URL.createObjectURL(file));
  }

  function removePhoto() {
    setPhotoError(undefined);
    setAvatar({ type: "remove" });
    setPreview(PLACEHOLDER_AVATAR);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validateEditProfile(form);
    setErrors(validation);
    setFormError(undefined);
    if (Object.keys(validation).length > 0) return;

    setPending(true);
    try {
      await onSave(editsFromForm(form), avatar);
    } catch (err) {
      const code = err instanceof ApiError ? err.code : "";
      const field = err instanceof ApiError && err.field ? FIELD_OF_API[err.field] : undefined;
      if (field) setErrors({ [field]: "profile.editModal.error.invalidField" });
      else if (PHOTO_ERRORS[code]) setPhotoError(PHOTO_ERRORS[code]);
      else if (code === "network_error") setFormError("profile.editModal.error.network");
      else setFormError("profile.editModal.error.saveFailed");
      setPending(false);
    }
  }

  const error = (field: keyof EditProfileForm) => (errors[field] ? t(errors[field]) : undefined);
  const byName = (a: { label: string }, b: { label: string }) => a.label.localeCompare(b.label, language);
  const languageOptions = spokenLanguageOptions(language);
  const countryOptions = COUNTRY_CODES.map((code) => ({ value: code, label: countryName(code, language) })).sort(byName);
  const bioLength = [...form.bio].length;
  const hasPhoto = preview !== PLACEHOLDER_AVATAR;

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
          <img src={preview} alt={t("profile.editModal.photoPreview")} />
          <div className={styles.photoActions}>
            <input
              ref={fileRef}
              id="edit-photo"
              type="file"
              accept={AVATAR_LIMITS.types.join(",")}
              className={styles.fileInput}
              onChange={handlePhoto}
              aria-label={t("profile.editModal.photoChange")}
              {...describedBy("edit-photo", t("profile.editModal.photoHint"), photoError && t(photoError))}
            />
            <Button variant="secondary" onClick={() => fileRef.current?.click()}>
              {t("profile.editModal.photoChange")}
            </Button>
            {hasPhoto && (
              <button type="button" className={styles.linkButton} onClick={removePhoto}>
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
              <Field id="edit-username" label={t("profile.editModal.nickname")} hint={t("profile.editModal.nicknameReadOnly")}>
                <input
                  id="edit-username"
                  value={player.username}
                  readOnly
                  {...describedBy("edit-username", t("profile.editModal.nicknameReadOnly"))}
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
                  max={PROFILE_LIMITS.languages}
                  maxMessage={t("profile.editModal.error.languagesTooMany")}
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
                  <SearchSelect
                    id="edit-division"
                    searchable={false}
                    options={ROMAN.map((roman, index) => ({ value: String(index + 1), label: roman }))}
                    value={form.rankDivision}
                    onChange={(value) => update("rankDivision", value)}
                    placeholder={t("profile.editModal.divisionPlaceholder")}
                    invalid={Boolean(errors.rankDivision)}
                    describedBy={errors.rankDivision ? "edit-division-error" : undefined}
                  />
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

          {formError && (
            <p className={styles.formError} role="alert">
              {t(formError)}
            </p>
          )}

          <div className={styles.actions}>
            <Button type="submit" className={styles.primaryAction} disabled={pending}>
              {pending ? t("profile.editModal.saving") : t("profile.editModal.save")}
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
