import { defineConfig, lazyPlugins, loadEnv } from "vite-plus";
import solid from "@solidjs/vite-plugin";
import solidV2 from "eslint-plugin-solid/configs/v2";

// API_PORT は mise daemons が export する。worktree ごとに値が変わる。
// loadEnv は process.env の API_ で始まる変数も読む
export default defineConfig(({ mode }) => ({
  fmt: {},
  lint: {
    jsPlugins: ["eslint-plugin-solid", { name: "vite-plus", specifier: "vite-plus/oxlint-plugin" }],
    ignorePatterns: ["**/*.gen.*", "dist/**"],
    settings: solidV2.settings,
    rules: {
      ...solidV2.rules,
      "vite-plus/prefer-vite-plus-imports": "error",
    },
    options: { typeAware: true, typeCheck: true },
  },
  // start mode: エントリ・dev サーバー・ビルドをプラグインが受け持つ（index.html 不要）
  plugins: lazyPlugins(() => [solid({ start: true, diagnostics: true })]),
  server: {
    proxy: {
      "/api": {
        target: `http://127.0.0.1:${loadEnv(mode, ".", "API_").API_PORT ?? "4000"}`,
        rewrite: (path) => path.replace(/^\/api/, ""),
      },
    },
  },
  build: {
    target: "esnext",
    assetsInlineLimit: 0,
  },
}));
