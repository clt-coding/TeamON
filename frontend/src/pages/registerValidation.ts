export type RegisterFormData = {
  email: string;
  password: string;
  repeatPassword: string;
  username: string;
  discordTag: string;
  age: string;
  country: string;
  languages: string;
  position: string;
  rank: string;
};

export type RegisterErrors = Partial<
  Record<keyof RegisterFormData, string>
>;

export function validateRegistration(
  data: RegisterFormData
): RegisterErrors {
  const errors: RegisterErrors = {};

  // Email
  if (!data.email.trim()) {
    errors.email = "Email jest wymagany";
  } else if (
    !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(data.email.trim())
  ) {
    errors.email = "Podaj poprawny adres email";
  }

  // Password
  if (!data.password) {
    errors.password = "Hasło jest wymagane";
  } else if (data.password.length < 8) {
    errors.password = "Hasło musi mieć minimum 8 znaków";
  }

  // Repeat password
  if (!data.repeatPassword) {
    errors.repeatPassword = "Powtórz hasło";
  } else if (data.password !== data.repeatPassword) {
    errors.repeatPassword = "Hasła nie są identyczne";
  }

  // Username
  const username = data.username.trim();

  if (!username) {
    errors.username = "Nazwa użytkownika jest wymagana";
  } else if (username.length < 3 || username.length > 20) {
    errors.username = "Nazwa musi mieć od 3 do 20 znaków";
  }

  // Discord
  if (!data.discordTag.trim()) {
    errors.discordTag = "Discord tag jest wymagany";
  }

  // Age
  const age = Number(data.age);

  if (
    !data.age.trim() ||
    !Number.isInteger(age) ||
    age < 13 ||
    age > 100
  ) {
    errors.age = "Podaj wiek od 13 do 100 lat";
  }

  // Country
  if (!data.country.trim()) {
    errors.country = "Kraj jest wymagany";
  }

  // Languages
  const languages = data.languages
    .split(",")
    .map((language) => language.trim())
    .filter(Boolean);

  if (languages.length === 0) {
    errors.languages = "Podaj przynajmniej jeden język";
  }

  // Position
  const positions = ["Top", "Jungle", "Mid", "Bot", "Support"];

  if (!positions.includes(data.position)) {
    errors.position = "Wybierz główną pozycję";
  }

  return errors;
}

//separate validation from the page because we can test the validation independently from the design.
//password 8char min