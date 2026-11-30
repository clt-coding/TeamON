/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the backend, e.g. http://localhost:8080 (default) or https://api.teamon.pl. */
  readonly VITE_API_URL?: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
