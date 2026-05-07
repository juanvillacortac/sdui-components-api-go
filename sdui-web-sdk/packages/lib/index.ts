import type { ComponentProps } from "svelte";
import Webview from "./src/Webview.wc.svelte";

export { default as Webview } from "./src/Webview.wc.svelte";
export { WebviewContext } from "./src/context.svelte";
export { default as ComponentRenderer } from "./src/ComponentRenderer.wc.svelte";
export { default as CustomComponent } from "./src/CustomComponent.wc.svelte";
export type WebviewProps = ComponentProps<Webview>;
