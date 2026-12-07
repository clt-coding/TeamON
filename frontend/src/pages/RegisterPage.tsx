import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "react-router";
import { useMockAuth } from "../context/useMockAuth";
import { ROUTES } from "../routes";
import {
  validateRegistration,
  type RegisterFormData,
} from "./registerValidation";
import styles from "./RegisterPage.module.css";

const initialForm: RegisterFormData = {
  email: "",
  password: "",
  repeatPassword: "",
  username: "",
  discordTag: "",
  age: "",
  country: "",
  languages: "",
  position: "",
  rank: "",
};

const ranks = [
  "Iron",
  "Bronze",
  "Silver",
  "Gold",
  "Platinum",
  "Emerald",
  "Diamond",
  "Master",
  "Grandmaster",
  "Challenger",
];

export function RegisterPage() {
  const navigate = useNavigate();
  const { registerUser } = useMockAuth();

  const [form, setForm] = useState(initialForm);
  const [errors, setErrors] = useState<
    Partial<Record<keyof RegisterFormData, string>>
  >({});

  function updateField(
    field: keyof RegisterFormData,
    value: string
  ) {
    setForm((previous) => ({
      ...previous,
      [field]: value,
    }));

    setErrors((previous) => ({
      ...previous,
      [field]: undefined,
    }));
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    const validationErrors = validateRegistration(form);

    setErrors(validationErrors);

    if (Object.keys(validationErrors).length > 0) {
      return;
    }

    const newUser = {
      email: form.email.trim().toLowerCase(),
      username: form.username.trim(),
      discordTag: form.discordTag.trim(),
      age: Number(form.age),
      country: form.country.trim(),
      languages: form.languages
        .split(",")
        .map((language) => language.trim())
        .filter(Boolean),
      position: form.position,
      ...(form.rank ? { rank: form.rank } : {}),
    };

    registerUser(newUser);

    navigate(ROUTES.dashboard);
  }

  function renderError(field: keyof RegisterFormData) {
    if (!errors[field]) return null;

    return (
      <span className={styles.error} role="alert">
        {errors[field]}
      </span>
    );
  }

  return (
    <main className={styles.page}>
      <div className={styles.backgroundOrb} />

      <div className={styles.container}>
        <Link to={ROUTES.home} className={styles.backLink}>
          ← Powrót na stronę główną
        </Link>

        <header className={styles.heading}>
          <span className={styles.eyebrow}>TEAMON COMMUNITY</span>
          <h1>Dołącz do <span>TeamON</span></h1>
          <p>
            Stwórz profil gracza i znajdź ludzi do wspólnej gry.
          </p>
        </header>

        <form
          className={styles.form}
          onSubmit={handleSubmit}
          noValidate
        >
          <section className={styles.section}>
            <h2>01 / Konto</h2>

            <div className={styles.field}>
              <label htmlFor="email">Adres email</label>
              <input
                id="email"
                type="email"
                autoComplete="email"
                value={form.email}
                onChange={(event) =>
                  updateField("email", event.target.value)
                }
                aria-invalid={Boolean(errors.email)}
                aria-describedby={errors.email ? "email-error" : undefined}
              />
              {renderError("email")}
            </div>

            <div className={styles.twoColumns}>
              <div className={styles.field}>
                <label htmlFor="password">Hasło</label>
                <input
                  id="password"
                  type="password"
                  autoComplete="new-password"
                  value={form.password}
                  onChange={(event) =>
                    updateField("password", event.target.value)
                  }
                  aria-invalid={Boolean(errors.password)}
                />
                {renderError("password")}
              </div>

              <div className={styles.field}>
                <label htmlFor="repeatPassword">
                  Powtórz hasło
                </label>
                <input
                  id="repeatPassword"
                  type="password"
                  autoComplete="new-password"
                  value={form.repeatPassword}
                  onChange={(event) =>
                    updateField("repeatPassword", event.target.value)
                  }
                  aria-invalid={Boolean(errors.repeatPassword)}
                />
                {renderError("repeatPassword")}
              </div>
            </div>

            <div className={styles.field}>
              <label htmlFor="username">Nazwa użytkownika</label>
              <input
                id="username"
                type="text"
                autoComplete="username"
                value={form.username}
                onChange={(event) =>
                  updateField("username", event.target.value)
                }
                aria-invalid={Boolean(errors.username)}
              />
              {renderError("username")}
            </div>
          </section>

          <section className={styles.section}>
            <h2>02 / Profil gracza</h2>

            <div className={styles.field}>
              <label htmlFor="discordTag">Discord tag</label>
              <input
                id="discordTag"
                type="text"
                placeholder="np. player123"
                value={form.discordTag}
                onChange={(event) =>
                  updateField("discordTag", event.target.value)
                }
                aria-invalid={Boolean(errors.discordTag)}
              />
              <small>
                Twój Discord pozostaje prywatny do momentu
                zaakceptowania zgłoszenia przez kapitana drużyny.
              </small>
              {renderError("discordTag")}
            </div>

            <div className={styles.twoColumns}>
              <div className={styles.field}>
                <label htmlFor="age">Wiek</label>
                <input
                  id="age"
                  type="number"
                  min="13"
                  max="100"
                  value={form.age}
                  onChange={(event) =>
                    updateField("age", event.target.value)
                  }
                  aria-invalid={Boolean(errors.age)}
                />
                {renderError("age")}
              </div>

              <div className={styles.field}>
                <label htmlFor="country">Kraj</label>
                <input
                  id="country"
                  type="text"
                  placeholder="np. Polska"
                  autoComplete="country-name"
                  value={form.country}
                  onChange={(event) =>
                    updateField("country", event.target.value)
                  }
                  aria-invalid={Boolean(errors.country)}
                />
                {renderError("country")}
              </div>
            </div>

            <div className={styles.field}>
              <label htmlFor="languages">
                Języki, którymi się posługujesz
              </label>
              <input
                id="languages"
                type="text"
                placeholder="np. Polski, English, German"
                value={form.languages}
                onChange={(event) =>
                  updateField("languages", event.target.value)
                }
                aria-invalid={Boolean(errors.languages)}
              />
              <small>Oddziel języki przecinkami.</small>
              {renderError("languages")}
            </div>

            <div className={styles.field}>
              <label htmlFor="position">Główna pozycja</label>
              <select
                id="position"
                value={form.position}
                onChange={(event) =>
                  updateField("position", event.target.value)
                }
                aria-invalid={Boolean(errors.position)}
              >
                <option value="">Wybierz pozycję</option>
                <option value="Top">Top</option>
                <option value="Jungle">Jungle</option>
                <option value="Mid">Mid</option>
                <option value="Bot">Bot / ADC</option>
                <option value="Support">Support</option>
              </select>
              {renderError("position")}
            </div>
          </section>

          <section className={styles.section}>
            <h2>03 / Ranga</h2>

            <div className={styles.field}>
              <label htmlFor="rank">Obecna ranga (opcjonalnie)</label>
              <select
                id="rank"
                value={form.rank}
                onChange={(event) =>
                  updateField("rank", event.target.value)
                }
              >
                <option value="">Nie podano</option>
                {ranks.map((rank) => (
                  <option key={rank} value={rank}>
                    {rank}
                  </option>
                ))}
              </select>
            </div>
          </section>

          <button type="submit" className={styles.submitButton}>
            Utwórz konto →
          </button>

          <p className={styles.loginLink}>
            Masz już konto?{" "}
            <Link to={ROUTES.login}>Zaloguj się</Link>
          </p>
        </form>
      </div>
    </main>
  );
}