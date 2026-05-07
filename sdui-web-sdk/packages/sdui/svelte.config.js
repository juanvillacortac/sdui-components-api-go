import { vitePreprocess } from "@sveltejs/vite-plugin-svelte";
import unocss from "@unocss/svelte-scoped/preprocess";

export default {
  // Consult https://github.com/sveltejs/svelte-preprocess
  // for more information about preprocessors
  preprocess: [
    vitePreprocess(),
    unocss({
      configOrPath: "../../uno.config.ts",
    }),
  ],
  compilerOptions: {
    customElement: true,
  },
};
