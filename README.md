# TeamON 🎮

**TeamON** is a modern web application designed to streamline esports matchmaking and team building, starting with *League of Legends*.

Built as a dedicated alternative to generic Discord servers, TeamON solves the struggle of finding the right players for a duo queue or filling the last missing spot for a tournament. It provides a structured, filter-driven environment to connect players based on specific gaming criteria.

### Key Features

* **Detailed Player Profiles:** Showcase your rank, preferred roles, experience, and spoken languages.
* **Advanced Filtering:** Easily search the database by specific positions (Top, Jungle, Mid, Bot, Support), ranks, and voice-chat preferences.
* **Dynamic Listing System:** Post custom team announcements detailing exactly who you are looking for, or browse and apply to open slots.
* **Secure Matchmaking:** Discord tags remain private until a team captain officially accepts a player's application, ensuring safe and organized communication.

### Documentation

* [Contributing](docs/CONTRIBUTING.md): how we work (stories, branches, PRs, merging)
* [Architecture](docs/ARCHITECTURE.md): how the project is structured and the plan for the Go backend
* [Sequence diagrams](docs/sequence-diagrams.md): how the main use cases flow between the player, the interface, the API and the database (in Polish and English)
* [Frontend](frontend/README.md): running the web app, env variables, calling the API
* [Backend](backend/README.md): running the API, database and migrations, endpoints

### Credits

Rank emblems in `frontend/public/ranks/` are the Season 2023 (Split 2) rank crests from the [League of Legends Wiki](https://wiki.leagueoflegends.com/en-us/Rank). League of Legends and its artwork are © Riot Games, used under Riot's [Legal Jibber Jabber](https://www.riotgames.com/en/legal) fan-content policy. TeamON isn't endorsed by Riot Games.
