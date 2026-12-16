# Diagramy sekwencji / Sequence diagrams

[Polski](#polski) · [English](#english)

---

## Polski

Diagramy pokazują przepływ: **Gracz → Interfejs → API → Baza danych**.
Pliki `.drawio.svg` można otworzyć i edytować w draw.io.

| Nr  | Przypadek użycia                                                  | Endpointy                                                                                     |
| --- | ----------------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| 1   | Zgłoszenie do drużyny (ApplyToTeam)                               | `POST /listings/{id}/applications`                                                            |
| 2   | Rozpatrzenie zgłoszenia (ManageApplication)                       | `GET /listings/{id}/applications`, `PATCH /applications/{id}/decision`                        |
| 3   | Wymiana Discordów po akceptacji                                   | `GET /me/applications`, `GET /applications/{id}/contact`                                      |
| 4   | Wystawienie ogłoszenia                                            | `POST /listings`                                                                              |
| 5   | Wycofanie zgłoszenia                                              | `POST /applications/{id}/withdraw`                                                            |
| 6   | Wyszukiwanie i filtrowanie graczy (SearchPlayers + FilterPlayers) | `GET /listings`, `GET /players/{username}`                                                    |
| 7   | Przeglądanie i filtrowanie ogłoszeń (ListOffers)                  | `GET /listings`, `GET /listings/{id}`                                                         |
| 8   | Rejestracja konta (Register)                                      | `POST /auth/email/start`, `POST /auth/email/verify`, `POST /auth/register`, `PUT /me/profile` |
| 9   | Logowanie (Login)                                                 | `POST /auth/login` lub `POST /auth/email/start` + `POST /auth/email/verify`                   |
| 10  | Wylogowanie (Logout)                                              | `POST /auth/logout`                                                                           |
| 11  | Edycja profilu gracza (ManageProfile)                             | `GET /me/profile`, `PUT /me/profile`                                                          |

### 1. Gracz wysyła zgłoszenie do drużyny (ApplyToTeam)

Gracz zgłasza się do aktywnego ogłoszenia. Musi mieć Discord w profilu, nie może zgłosić się do własnego ogłoszenia ani zgłosić się drugi raz.

![Zgłoszenie do drużyny](diagrams/polish/01-apply.drawio.svg)

### 2. Rozpatrzenie zgłoszenia przez kapitana (ManageApplication)

Kapitan przegląda zgłoszenia do swojego ogłoszenia i akceptuje lub odrzuca te, które oczekują. Po akceptacji obie strony widzą swoje Discordy (diagram 3).

![Rozpatrzenie zgłoszenia](diagrams/polish/02-decision.drawio.svg)

### 3. Wymiana Discordów po akceptacji zgłoszenia

Po akceptacji kapitan widzi Discord gracza, a gracz Discord kapitana. Nikt inny nie ma do nich dostępu.

![Wymiana Discordów](diagrams/polish/03-discord-exchange.drawio.svg)

### 4. Wystawienie ogłoszenia przez gracza

Gracz z uzupełnionym profilem i Discordem może mieć maksymalnie 5 aktywnych ogłoszeń.

![Wystawienie ogłoszenia](diagrams/polish/04-create-listing.drawio.svg)

### 5. Wycofanie zgłoszenia przez gracza

Gracz może wycofać tylko własne zgłoszenie, które jeszcze czeka na decyzję kapitana.

![Wycofanie zgłoszenia](diagrams/polish/05-withdraw.drawio.svg)

### 6. Wyszukiwanie i filtrowanie graczy (SearchPlayers + FilterPlayers)

Zakładka „Gracze”: ogłoszenia graczy (np. szukam duo na teraz) z filtrami i wejściem na profil autora.

![Wyszukiwanie graczy](diagrams/polish/06-search-players.drawio.svg)

### 7. Przeglądanie i filtrowanie ogłoszeń (ListOffers)

Zakładka „Ogłoszenia”: zapisy na turnieje z własnymi filtrami, szczegóły ogłoszenia z opcjami do wyboru i wejście na profil kapitana.

![Przeglądanie ogłoszeń](diagrams/polish/07-list-offers.drawio.svg)

### 8. Rejestracja konta (Register)

Kod na maila, weryfikacja kodu, a potem formularz z nazwą użytkownika, hasłem i danymi profilu.

![Rejestracja](diagrams/polish/08-register.drawio.svg)

### 9. Logowanie (Login)

Logowanie hasłem albo kodem wysłanym na maila. Po 5 złych hasłach logowanie hasłem jest blokowane na 15 minut.

![Logowanie](diagrams/polish/09-login.drawio.svg)

### 10. Wylogowanie (Logout)

Sesja jest unieważniana w bazie, więc stary token od razu przestaje działać.

![Wylogowanie](diagrams/polish/10-logout.drawio.svg)

### 11. Edycja profilu gracza (ManageProfile)

Gracz edytuje swój profil. Zapisany Discord można zmienić, ale nie usunąć.

![Edycja profilu](diagrams/polish/11-profile.drawio.svg)

---

## English

The diagrams show the flow: **Player → Interface → API → Database**.
The `.drawio.svg` files can be opened and edited in draw.io.

| No. | Use case                                                  | Endpoints                                                                                     |
| --- | --------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| 1   | Apply to a team (ApplyToTeam)                             | `POST /listings/{id}/applications`                                                            |
| 2   | Captain reviews an application (ManageApplication)        | `GET /listings/{id}/applications`, `PATCH /applications/{id}/decision`                        |
| 3   | Discord exchange after acceptance                         | `GET /me/applications`, `GET /applications/{id}/contact`                                      |
| 4   | Post a listing                                            | `POST /listings`                                                                              |
| 5   | Withdraw an application                                   | `POST /applications/{id}/withdraw`                                                            |
| 6   | Search and filter players (SearchPlayers + FilterPlayers) | `GET /listings`, `GET /players/{username}`                                                    |
| 7   | Browse and filter listings (ListOffers)                   | `GET /listings`, `GET /listings/{id}`                                                         |
| 8   | Sign up (Register)                                        | `POST /auth/email/start`, `POST /auth/email/verify`, `POST /auth/register`, `PUT /me/profile` |
| 9   | Sign in (Login)                                           | `POST /auth/login` or `POST /auth/email/start` + `POST /auth/email/verify`                    |
| 10  | Sign out (Logout)                                         | `POST /auth/logout`                                                                           |
| 11  | Edit player profile (ManageProfile)                       | `GET /me/profile`, `PUT /me/profile`                                                          |

### 1. Player applies to a team (ApplyToTeam)

The player applies to an active listing. They need a Discord username in their profile and can't apply to their own listing or apply twice.

![Apply to a team](diagrams/english/01-apply-en.drawio.svg)

### 2. Captain reviews an application (ManageApplication)

The captain sees the applications to their listing and accepts or rejects pending ones. After acceptance both sides can see each other's Discord (diagram 3).

![Review an application](diagrams/english/02-decision-en.drawio.svg)

### 3. Discord exchange after an application is accepted

After acceptance the captain sees the player's Discord and the player sees the captain's. Nobody else can see them.

![Discord exchange](diagrams/english/03-discord-exchange-en.drawio.svg)

### 4. Player posts a listing

A player with a profile and a Discord username can have up to 5 active listings.

![Post a listing](diagrams/english/04-create-listing-en.drawio.svg)

### 5. Player withdraws an application

A player can withdraw only their own application that is still waiting for the captain's decision.

![Withdraw an application](diagrams/english/05-withdraw-en.drawio.svg)

### 6. Search and filter players (SearchPlayers + FilterPlayers)

"Players" tab: players' listings (e.g. looking for a duo right now) with filters and a link to the author's profile.

![Search players](diagrams/english/06-search-players-en.drawio.svg)

### 7. Browse and filter listings (ListOffers)

"Listings" tab: tournament sign-ups with their own filters, listing details with options to apply for, and a link to the captain's profile.

![Browse listings](diagrams/english/07-list-offers-en.drawio.svg)

### 8. Sign up (Register)

A code sent by email, code verification, then a form with username, password and profile details.

![Sign up](diagrams/english/08-register-en.drawio.svg)

### 9. Sign in (Login)

Sign in with a password or with a code sent by email. After 5 wrong passwords, password sign-in is locked for 15 minutes.

![Sign in](diagrams/english/09-login-en.drawio.svg)

### 10. Sign out (Logout)

The session is revoked in the database, so the old token stops working right away.

![Sign out](diagrams/english/10-logout-en.drawio.svg)

### 11. Edit player profile (ManageProfile)

The player edits their profile. A saved Discord username can be changed but not removed.

![Edit profile](diagrams/english/11-profile-en.drawio.svg)
