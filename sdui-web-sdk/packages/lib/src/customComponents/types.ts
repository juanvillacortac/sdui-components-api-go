export type CompiledTemplate = {
  html: string;
  css: string;
  width?: string;
  height?: string;
};

export type TemplateSource = {
  name?: string;
  html: string;
  css: string;
  fields?: string;
  windi?: boolean;
  width?: number;
  height?: number;
  sizeUnit?: string;
};
