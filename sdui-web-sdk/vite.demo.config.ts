import { defineConfig } from "vite";
import { svelte, vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import unocss from "@unocss/svelte-scoped/preprocess";

// https://vitejs.dev/config/
export default defineConfig({
  root: "./packages/demo/",
  resolve: {
    dedupe: ["svelte"],
  },
  assetsInclude: "**/*.wasm",
  build: {
    outDir: "../../dist/demo",
    emptyOutDir: true,
  },
  plugins: [
    svelte({
      preprocess: [
        vitePreprocess(),
        unocss({
          configOrPath: "./uno.config.ts",
        }),
      ],
      hot: false,
      compilerOptions: {
        customElement: true,
      },
    }),
  ],
});
