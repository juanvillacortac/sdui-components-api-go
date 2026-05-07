import { defineConfig } from "vite";
import { svelte, vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import { transform } from "esbuild";
import pkg from "./package.json";
import unocss from "@unocss/svelte-scoped/preprocess";

// https://vitejs.dev/config/
export default defineConfig({
  root: "./packages/lib/",
  worker: {
    format: "es",
  },
  esbuild: {
    keepNames: true,
    minifySyntax: true,
    minifyWhitespace: true,
    minifyIdentifiers: true,
  },
  build: {
    outDir: "../../dist/lib",
    cssMinify: true,
    emptyOutDir: true,
    lib: {
      entry: "./index.ts",
      formats: ["es", "umd"],
      name: pkg.name.replace(/-./g, (char) => char[1].toUpperCase()),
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
    // minifyEs(),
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
