import { svelte, vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import { transform } from "esbuild";
import unocss from "@unocss/svelte-scoped/preprocess";
import { defineConfig } from "vite";

// https://vitejs.dev/config/
export default defineConfig({
  root: "./packages/sdui/",
  esbuild: {
    keepNames: true,
    minifySyntax: true,
    minifyWhitespace: true,
    minifyIdentifiers: true,
  },
  assetsInclude: "**/*.wasm",
  build: {
    outDir: "../../dist/sdui-web-sdk",
    cssMinify: true,
    emptyOutDir: true,
    lib: {
      entry: "./index.ts",
      formats: ["es", "umd"],
      name: "sdui-web-sdk",
      fileName: (format) =>
        ({
          es: `sdui-web-sdk.js`,
          umd: `sdui-web-sdk.umd.js`,
        })[format],
    },
    rollupOptions: {},
  },
  plugins: [
    svelte({
      preprocess: [
        vitePreprocess(),
        unocss({
          configOrPath: "./uno.config.ts",
        }),
      ],
      compilerOptions: {
        customElement: true,
      },
    }),
    minifyEs(),
  ],
});

// Workaround for https://github.com/vitejs/vite/issues/6555
function minifyEs() {
  return {
    name: "minifyEs",
    renderChunk: {
      order: "post" as const,
      async handler(code, chunk, outputOptions) {
        return await transform(code, {
          minify: true,
          minifyWhitespace: true,
          minifyIdentifiers: false,
          keepNames: true,
          minifySyntax: true,
        });
      },
    },
  };
}
