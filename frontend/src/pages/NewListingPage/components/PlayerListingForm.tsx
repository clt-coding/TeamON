import { useState, type FormEvent } from "react";
import { useNavigate } from "react-router";
import { ChampionFilter } from "../../../components/layout/Sidebar/ChampionFilter";
import { PlayerCard } from "../../../components/player/PlayerCard";
import { Button } from "../../../components/ui/Button";
import { describedBy, Field } from "../../../components/ui/Field";
import { SearchSelect } from "../../../components/ui/SearchSelect";
import { GAME_MODES } from "../../../data/gameModes";
import { languageName, SPOKEN_LANGUAGES } from "../../../data/spokenLanguages";
import { countryName, useTranslation, type TranslationKey } from "../../../i18n";
import { ApiError, createListing, type PlayerProfile } from "../../../lib/api";
import type { AvatarChange, ProfileEdits } from "../../../lib/profile";
import { ROUTES } from "../../../routes";
import type { GameMode, Player } from "../../../types";
import { cx } from "../../../utils/cx";
import { RankSelect } from "../../ProfilePage/components/EditProfileModal/RankSelect";
import { RolePicker } from "../../ProfilePage/components/EditProfileModal/RolePicker";
import { hasDivisions } from "../../ProfilePage/components/EditProfileModal/validation";
import type { DashboardLocationState } from "../../DashboardPage/DashboardPage";
import {
  listingInputFromForm,
  newListingFormFromPlayer,
  previewPlayer,
  profileChanged,
  profileEditsFromForm,
} from "../form";
import {
  MAX_CHAMPIONS,
  MAX_DESCRIPTION_LENGTH,
  TITLE_LIMITS,
  validateNewListing,
  type NewListingErrors,
  type NewListingForm,
} from "../validation";
import styles from "../NewListingPage.module.css";

export interface PlayerListingFormProps {
  /** The signed-in player (username, avatar, age, country come from here). */
  player: Player;
  /** The saved profile; null when it was never saved. */
  profile: PlayerProfile | null;
  saveProfile: (edits: ProfileEdits, avatar: AvatarChange) => Promise<void>;
}

// API field (ApiError.field of "invalid_field") -> form field.
const FIELD_OF_API: Record<string, keyof NewListingForm> = {
  title: "title",
  description: "description",
  roles: "positions",
  positions: "positions",
  languages: "languages",
  rank: "rankDivision",
  rankDivision: "rankDivision",
  yearsPlaying: "yearsPlaying",
  favoriteChampions: "champions",
  gameModes: "gameModes",
};

const FORM_ERRORS: Record<string, TranslationKey> = {
  too_many_listings: "newListing.error.tooManyListings",
  profile_required: "newListing.error.profileRequired",
  network_error: "newListing.error.network",
};

const ROMAN = ["I", "II", "III", "IV"];

export function PlayerListingForm({ player, profile, saveProfile }: PlayerListingFormProps) {
  const { t, language } = useTranslation();
  const navigate = useNavigate();
  const [form, setForm] = useState(() => newListingFormFromPlayer(player));
  const [errors, setErrors] = useState<NewListingErrors>({});
  const [formError, setFormError] = useState<TranslationKey>();
  const [pending, setPending] = useState(false);

  function update<K extends keyof NewListingForm>(field: K, value: NewListingForm[K]) {
    setForm((prev) => ({ ...prev, [field]: value }));
    setErrors((prev) => ({ ...prev, [field]: undefined }));
  }

  function updateChampions(champions: string[]) {
    if (champions.length > MAX_CHAMPIONS) {
      setErrors((prev) => ({ ...prev, champions: "newListing.error.tooManyChampions" }));
      return;
    }
    update("champions", champions);
  }

  function toggleGameMode(mode: GameMode) {
    update("gameModes", form.gameModes.includes(mode) ? form.gameModes.filter((m) => m !== mode) : [...form.gameModes, mode]);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const validation = validateNewListing(form);
    setErrors(validation);
    setFormError(undefined);
    if (Object.keys(validation).length > 0) return;

    setPending(true);
    try {
      // The card shows the profile, so its fields are saved there first
      // (a listing also needs a saved profile).
      const edits = profileEditsFromForm(player, form);
      if (profileChanged(profile, edits)) await saveProfile(edits, { type: "keep" });
      await createListing(listingInputFromForm(form));
      const state: DashboardLocationState = { published: true };
      navigate(ROUTES.dashboard, { state });
    } catch (err) {
      const code = err instanceof ApiError ? err.code : "";
      const field = err instanceof ApiError && err.field ? FIELD_OF_API[err.field] : undefined;
      if (code === "invalid_field" && field) setErrors({ [field]: "newListing.error.invalidField" });
      else setFormError(FORM_ERRORS[code] ?? "newListing.error.publishFailed");
      setPending(false);
    }
  }

  const error = (field: keyof NewListingForm) => (errors[field] ? t(errors[field]) : undefined);
  const byName = (a: { label: string }, b: { label: string }) => a.label.localeCompare(b.label, language);
  const languageOptions = SPOKEN_LANGUAGES.map((code) => ({ value: code, label: languageName(code, language) })).sort(byName);
  const titleCount = t("newListing.charCount", { count: [...form.title].length, max: TITLE_LIMITS.max });
  const descriptionCount = t("newListing.charCount", { count: [...form.description].length, max: MAX_DESCRIPTION_LENGTH });
  const championsHint = t("newListing.championsHint", { max: MAX_CHAMPIONS });
  const preview = previewPlayer(player, form, t("newListing.previewTitle"));

  return (
    <div className={styles.formLayout}>
      <form className={styles.form} onSubmit={handleSubmit} noValidate aria-labelledby="new-listing-form-title">
        <h2 id="new-listing-form-title" className={styles.formTitle}>
          {t("newListing.formTitle")}
        </h2>

        <fieldset className={styles.section}>
          <legend>{t("newListing.sectionListing")}</legend>
          <Field id="listing-title" label={t("newListing.title")} hint={titleCount} error={error("title")}>
            <input
              id="listing-title"
              value={form.title}
              maxLength={TITLE_LIMITS.max}
              placeholder={t("newListing.titlePlaceholder")}
              onChange={(event) => update("title", event.target.value)}
              {...describedBy("listing-title", titleCount, error("title"))}
            />
          </Field>
          <Field id="listing-description" label={t("newListing.description")} hint={descriptionCount} error={error("description")}>
            <textarea
              id="listing-description"
              value={form.description}
              rows={5}
              maxLength={MAX_DESCRIPTION_LENGTH}
              placeholder={t("newListing.descriptionPlaceholder")}
              onChange={(event) => update("description", event.target.value)}
              {...describedBy("listing-description", descriptionCount, error("description"))}
            />
          </Field>
        </fieldset>

        <fieldset className={styles.section}>
          <legend>{t("newListing.sectionPlayer")}</legend>
          <p className={styles.hint}>{t("newListing.profileNote")}</p>

          <div className={styles.group}>
            <span id="listing-roles-label" className={styles.groupLabel}>
              {t("newListing.position")}
            </span>
            <small id="listing-roles-hint" className={styles.hint}>
              {t("newListing.positionHint")}
            </small>
            <RolePicker
              value={form.positions}
              onChange={(value) => update("positions", value)}
              labelledBy="listing-roles-label"
              describedBy={errors.positions ? "listing-roles-hint listing-roles-error" : "listing-roles-hint"}
              fillLabel="Fill"
            />
            {errors.positions && (
              <span id="listing-roles-error" className={styles.error} role="alert">
                {t(errors.positions)}
              </span>
            )}
          </div>

          <div className={styles.twoColumns}>
            <Field id="listing-rank" label={t("profile.editModal.rank")}>
              <RankSelect
                id="listing-rank"
                value={form.rankTier}
                onChange={(tier) => {
                  update("rankTier", tier);
                  if (!hasDivisions(tier)) update("rankDivision", "");
                }}
                unrankedLabel={t("profile.editModal.unranked")}
              />
            </Field>
            {hasDivisions(form.rankTier) && (
              <Field id="listing-division" label={t("profile.editModal.division")} error={error("rankDivision")}>
                <SearchSelect
                  id="listing-division"
                  searchable={false}
                  options={ROMAN.map((roman, index) => ({ value: String(index + 1), label: roman }))}
                  value={form.rankDivision}
                  onChange={(value) => update("rankDivision", value)}
                  placeholder={t("profile.editModal.divisionPlaceholder")}
                  invalid={Boolean(errors.rankDivision)}
                  describedBy={errors.rankDivision ? "listing-division-error" : undefined}
                />
              </Field>
            )}
          </div>

          <div className={styles.twoColumns}>
            <Field id="listing-languages" label={t("profile.editModal.languages")} error={error("languages")}>
              <SearchSelect
                id="listing-languages"
                multiple
                options={languageOptions}
                value={form.languages}
                onChange={(value) => update("languages", value)}
                placeholder={t("profile.editModal.languagesPlaceholder")}
                searchLabel={t("profile.editModal.search")}
                noResults={t("profile.editModal.noResults")}
                countLabel={(count) => t("profile.editModal.selectedCount", { count })}
                invalid={Boolean(errors.languages)}
                describedBy={errors.languages ? "listing-languages-error" : undefined}
              />
            </Field>
            <Field id="listing-years" label={t("newListing.yearsPlaying")} error={error("yearsPlaying")}>
              <input
                id="listing-years"
                type="number"
                inputMode="numeric"
                min={0}
                max={30}
                value={form.yearsPlaying}
                onChange={(event) => update("yearsPlaying", event.target.value)}
                {...describedBy("listing-years", undefined, error("yearsPlaying"))}
              />
            </Field>
          </div>

          <div className={styles.group} role="radiogroup" aria-labelledby="listing-voice-label">
            <span id="listing-voice-label" className={styles.groupLabel}>
              {t("newListing.voiceChat")}
            </span>
            <div className={styles.yesNo}>
              {[true, false].map((answer) => (
                <label key={String(answer)} className={cx(form.voiceChat === answer && styles.selected)}>
                  <input
                    type="radio"
                    name="listing-voice-chat"
                    checked={form.voiceChat === answer}
                    onChange={() => update("voiceChat", answer)}
                  />
                  {answer ? t("newListing.voiceDiscord") : t("newListing.voiceNone")}
                </label>
              ))}
            </div>
          </div>

          <div className={styles.group}>
            <span id="listing-champions-label" className={styles.groupLabel}>
              {t("newListing.champions")}
            </span>
            <small id="listing-champions-hint" className={styles.hint}>
              {championsHint}
            </small>
            <ChampionFilter
              labelId="listing-champions-label"
              variant="form"
              value={form.champions}
              onChange={updateChampions}
            />
            {errors.champions && (
              <span className={styles.error} role="alert">
                {t(errors.champions)}
              </span>
            )}
          </div>

          <div className={styles.group}>
            <span id="listing-modes-label" className={styles.groupLabel}>
              {t("newListing.gameModes")}
            </span>
            <div className={styles.chips} role="group" aria-labelledby="listing-modes-label">
              {GAME_MODES.map((mode) => (
                <button
                  type="button"
                  key={mode}
                  aria-pressed={form.gameModes.includes(mode)}
                  className={cx(form.gameModes.includes(mode) && styles.selected)}
                  onClick={() => toggleGameMode(mode)}
                >
                  {mode}
                </button>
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
            {pending ? t("newListing.publishing") : t("newListing.publish")}
          </Button>
          <Button variant="secondary" onClick={() => navigate(ROUTES.dashboard)}>
            {t("newListing.cancel")}
          </Button>
        </div>
      </form>

      <aside className={styles.preview} aria-labelledby="listing-preview-title">
        <h2 id="listing-preview-title" className={styles.previewTitle}>
          {t("newListing.preview")}
        </h2>
        {/* Only a picture of the card: it can't be opened or focused. */}
        <div inert className={styles.previewCard}>
          <PlayerCard player={preview} onOpen={() => {}} />
        </div>
        <dl className={styles.readOnly}>
          <div>
            <dt>{t("profile.editModal.nickname")}</dt>
            <dd>{player.username}</dd>
          </div>
          {player.age > 0 && (
            <div>
              <dt>{t("profile.age")}</dt>
              <dd>{player.age}</dd>
            </div>
          )}
          {player.flag && (
            <div>
              <dt>{t("profile.country")}</dt>
              <dd>{countryName(player.flag, language)}</dd>
            </div>
          )}
        </dl>
        <small className={styles.hint}>{t("newListing.readOnlyNote")}</small>
      </aside>
    </div>
  );
}
