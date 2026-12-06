import { Link } from "react-router";
import { ROUTES } from "../routes";
import styles from "./RegisterPage.module.css";

export function LoginPage() {
  return (
    <main className={styles.page}>
      <div className={styles.container}>
        <Link to={ROUTES.home} className={styles.backLink}>
          ← Powrót na stronę główną
        </Link>

        <header className={styles.heading}>
          <span className={styles.eyebrow}>TEAMON COMMUNITY</span>
          <h1>Witaj <span>ponownie</span></h1>
          <p>Logowanie nie jest jeszcze dostępne w wersji demonstracyjnej.</p>
        </header>

        <div className={styles.form}>
          <p className={styles.loginLink}>
            Nie masz jeszcze konta?
            {" "}
            <Link to={ROUTES.register}>Zarejestruj się</Link>
          </p>
        </div>
      </div>
    </main>
  );
}