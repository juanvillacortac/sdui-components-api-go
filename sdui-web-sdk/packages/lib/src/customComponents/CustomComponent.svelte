<script lang="ts">
  import { onMount, onDestroy, untrack } from "svelte";
  import CompilerWorker from "./compiler.worker?worker&inline";
  import type { CompiledTemplate, TemplateSource } from "./types";

  let parent: HTMLDivElement | undefined = $state();
  let element: HTMLDivElement | undefined = $state();
  let shadow: ShadowRoot | undefined = $state();

  let styleEl: HTMLStyleElement | undefined = $state();
  let containerEl: HTMLDivElement | undefined = $state();
  let innerEl: HTMLDivElement | undefined = $state();

  function generateUID() {
    const firstPart = (Math.random() * 46656) | 0;
    const secondPart = (Math.random() * 46656) | 0;
    return (
      ("000" + firstPart.toString(36)).slice(-3) +
      ("000" + secondPart.toString(36)).slice(-3)
    );
  }

  let {
    template = {
      html: "",
      css: "",
      fields: "",
      windi: true,
    },
    error = "",
    compiled,
    notLoadFonts = false,
    darkMode,
    border,
    fitParent,
  }: {
    template?: TemplateSource;
    compiled?: CompiledTemplate;
    error?: string;
    notLoadFonts?: boolean;
    scaleFactor?: number;
    rotation?: number;
    darkMode?: boolean;
    draggable?: boolean;
    border?: boolean;
    fitParent?: boolean;
    dragPos?: { x: number; y: number };
  } = $props();
  let source = $derived(template as TemplateSource);

  let compiler: Worker | undefined = $state();
  let debug = $state(true);

  let uid: string = $state("");

  onMount(async () => {
    uid = generateUID();
    const bot = !!navigator.userAgent.match(
      "Lighthouse|Google Page Speed Insights|Googlebot",
    );
    if (bot) {
      return;
    }
    shadow = element?.attachShadow({ mode: "open" });

    compiler = new CompilerWorker();

    compiler.onmessage = ({ data }: MessageEvent<CompiledTemplate>) => {
      if (debug) {
        console.log(data);
      }
      compiled = data;
      error = "";
    };

    compiler.onerror = (event) => {
      error = event.message;
      if (compiled) {
        compiled.html = source.html;
      }
    };
  });

  onDestroy(() => {
    compiler?.terminate();
    if (typeof document !== "undefined") {
      document?.getElementById(`preview_fonts-${uid}`)?.remove();
    }
  });

  $effect(() => {
    if (source && compiler) {
      untrack(() => {
        compiler?.postMessage(source);
      });
    }
  });

  let existStyleEl = $derived(styleEl != undefined);

  $effect(() => {
    if (compiled?.css && existShadow && uid) {
      if (existStyleEl) untrack(() => shadow!.removeChild(styleEl!));
      untrack(() => {
        styleEl = document.createElement("style");
        styleEl.innerHTML = compiled!.css
          .replace("html {", ":host > * {")
          .replace("body {", ":host > * {");
        shadow!.appendChild(styleEl);

        const imports = compiled!.css.match(/@import\ url\((.*?)\);/gim);

        if (imports?.length && !notLoadFonts) {
          let shadowDomCssImports = document.getElementById(
            `preview_fonts-${uid}`,
          );
          if (!shadowDomCssImports) {
            shadowDomCssImports = document.createElement("style");
            shadowDomCssImports.id = `preview_fonts-${uid}`;
            document.head.append(shadowDomCssImports);
          }
          shadowDomCssImports.innerHTML = imports.join("\n");
        } else {
          document.getElementById(`preview_fonts-${uid}`)?.remove();
        }
      });
    }
  });

  function refreshLayout() {
    if (!containerEl || !innerEl || !element) return;
    element.style.width = `${compiled?.width}`;
    // element.style.height = `${compiled?.height}`;
    containerEl.style.overflow = "visible";
    containerEl = document.createElement("div");
    containerEl.style.width = `${compiled?.width}`;
    // containerEl.style.height = `${compiled?.height}`;
    innerEl.style.width = `${compiled?.width}`;
    // innerEl.style.height = `${compiled?.height}`;
  }

  let hovering = $state(false);

  let existShadow = $derived(shadow != undefined);
  let existContainerEl = $derived(containerEl != undefined);

  $effect(() => {
    if (compiled?.html || (compiled?.html === "" && existShadow)) {
      if (!existContainerEl) {
        untrack(() => {
          containerEl = document.createElement("div");
          // innerEl = document.createElement("div");
          containerEl.id = "inner";
          // containerEl.appendChild(innerEl);
          shadow!.appendChild(containerEl);
        });
      }
      untrack(() => {
        refreshLayout();
        containerEl!.innerHTML = compiled?.html || "";
      });
    }
  });

  $effect(() => {
    if (containerEl && innerEl && shadow) {
      let containerStyles = shadow.getElementById("container-styles");
      if (!containerStyles) {
        containerStyles = document.createElement("style");
        containerStyles.id = "container-styles";
        shadow.append(containerStyles);
      } else {
        document.getElementById("container-styles")?.remove();
      }
      containerStyles.innerHTML = `.outlined {
      position: relative;  
    }
    .outlined:after {
      width: 100%;
      height: 100%;
      position: absolute;
      top: 0;
      left: 0;
      content: '';
      outline: ${
        border || hovering
          ? `2px dashed ${
              darkMode ? "rgba(255, 255, 255, 0.5)" : "rgba(10, 10, 10, 0.4)"
            }`
          : "none"
      };
      outline-offset: -2px;
    }`;

      innerEl.classList.toggle("outlined", true);
      innerEl.classList.toggle("inner", true);
      // containerEl.style.outline = border
      //   ? `2px dashed ${
      //       $preferences.darkMode
      //         ? 'rgba(255, 255, 255, 0.5)'
      //         : 'rgba(10, 10, 10, 0.4)'
      //     }`
      //   : 'none'
      // containerEl.style.outlineOffset = '-2px'
      innerEl.style.position = "relative";
    }
  });
</script>

<div bind:this={parent} class:fitParent>
  <div bind:this={element} class="flex w-full flex-col"></div>
</div>

<style>
  * > div {
    position: relative;
    color: initial;
    font-family: initial;
    pointer-events: auto;
  }
  :global(.inner) {
    display: flex;
    width: 100%;
    position: relative;
    pointer-events: auto !important;
  }
  .fitParent {
    display: flex;
    width: 100%;
    height: 100%;
  }
</style>
