import {
  defineConfig,
  presetAttributify,
  presetIcons,
  presetUno,
  // transformerVariantGroup,
} from "unocss";
import presetWebFonts from "@unocss/preset-web-fonts";

export default defineConfig({
  shortcuts: {
    "flex-centered": "justify-center items-center",
    "size-screen": "w-full min-h-screen",
  },
  presets: [
    presetIcons(),
    presetUno({ dark: "class" }),
    presetAttributify({
      prefixedOnly: true,
      prefix: "data-un-",
    }),
    presetWebFonts({
      provider: "none",
      fonts: {
        sans: "Roboto",
      },
    }),
  ],
  // transformers: [transformerVariantGroup()],
});
