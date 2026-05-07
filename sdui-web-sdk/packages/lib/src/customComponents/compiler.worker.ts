import { compile } from "./compiler";
import type { TemplateSource } from "./types";

self.window = self;
addEventListener("message", ({ data }: MessageEvent<TemplateSource>) => {
  try {
    postMessage(compile(data));
  } catch (err) {
    console.log(err);
    if ((err as any).message) {
      throw new Error((err as any).message);
    }
  }
});
export { };
