import { Processor } from "windicss/lib";
import { StyleSheet } from "windicss/utils/style";
import { CSSParser, HTMLParser } from "windicss/utils/parser";

import type { Config } from "windicss/types/interfaces";

export function useWindiCSS(
  htmlCode: string,
  styleCode: string,
  config: Config = { darkMode: false },
) {
  const processor = new Processor(config);

  const preflightStyles = processor.preflight(htmlCode, true, true, true);

  const transformStyles = new CSSParser(styleCode, processor).parse();

  const classes = new HTMLParser(htmlCode)
    .parseClasses()
    .map((i) => i.result)
    .join(" ");

  const utilityStyles = processor.interpret(classes).styleSheet;

  const generatedCSS = new StyleSheet()
    .extend(preflightStyles)
    .extend(transformStyles)
    .extend(utilityStyles)
    .sort()
    .build();

  return { processor, generatedCSS };
}
