import type { CompiledTemplate, TemplateSource } from "./types";
import handlebars from "handlebars";
import { useWindiCSS } from "./windicss";

export const compile = (
  source: TemplateSource,
): CompiledTemplate | undefined => {
  try {
    let { html = "", css = "", fields = "" } = source;
    const payload = JSON.parse(fields || "{}");
    // let replacedHtml = replaceAll(html, "{{-", "<%");
    // replacedHtml = replaceAll(replacedHtml, "{{", "<%=");
    // replacedHtml = replaceAll(replacedHtml, "}}", "%>");
    // replacedHtml = replaceAll(
    //   replaceAll(replacedHtml, "<script>", "<%"),
    //   "</script>",
    //   "%>",
    // );

    try {
      const template = handlebars.compile(html, {
        preventIndent: true,
        strict: false,
      });
      html = template({
        ...payload,
        // ...helpers,
      });
    } catch { }
    try {
      // let replacedCss = replaceAll(css, "{{-", "<%");
      // replacedCss = replaceAll(replacedCss, "{{", "<%=");
      // replacedCss = replaceAll(replacedCss, "}}", "%>");
      const template = handlebars.compile(css, {
        preventIndent: true,
        strict: false,
      });
      css = template({
        ...payload,
        // ...helpers,
      });
    } catch { }

    if (source.windi || source.windi === undefined) {
      const { generatedCSS } = useWindiCSS(html, css);
      css = generatedCSS;
    }
    return {
      width: `${source.width || 100}${source.sizeUnit || "%"}`,
      height: `${source.height || 100}${source.sizeUnit || "%"}`,
      html,
      css,
    };
  } catch (err) {
    console.log(err);
    if ((err as any).message) {
      throw new Error((err as any).message);
    }
  }
};

function replaceAll(string: string, search: string, replace: string) {
  return string.split(search).join(replace);
}
