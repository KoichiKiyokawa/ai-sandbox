interface ImportMetaEnv {
  /** API のベース URL（例: http://127.0.0.1:4000） */
  readonly VITE_API_URL: string;
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}
