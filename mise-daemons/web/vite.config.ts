import { defineConfig, lazyPlugins } from "vite-plus";
import solid from "@solidjs/vite-plugin";
import solidV2 from "eslint-plugin-solid/configs/v2";

export default defineConfig({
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
  build: {
    target: "esnext",
    assetsInlineLimit: 0,
  },
});
