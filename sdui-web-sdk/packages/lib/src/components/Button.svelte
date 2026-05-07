<script lang="ts">
  import Label from "./base/Label.svelte";
  import type { LabelMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  interface ButtonMeta {
    action?: {
      destination?: string;
      type?: string;
    };
    alwaysActive?: boolean;
    disableBackgroundColor?: string;
    enableBackgroundColor?: string;
    title?: { meta: LabelMeta };
  }

  let {
    enableBackgroundColor,
    disableBackgroundColor,
    title,
    action,
    alwaysActive,
  }: ButtonMeta = $props();

  function onClick() {
    if (disabled) {
      return;
    }
    if (
      (action?.type == "navigate" || action?.type == "askForNavigation") &&
      action?.destination
    ) {
      ctx.navigate(action.destination);
    }
    // if (action?.type == "submit" && ctx.webviewData.pageKey) {
    //   ctx.navigate(ctx.webviewData.pageKey, {
    //     $submit: {
    //       valid: true,
    //       value: true,
    //     },
    //   });
    // }
  }

  let disabled = $derived.by(() => {
    if (alwaysActive) {
      return false;
    }
    for (const id in ctx.params) {
      if (!ctx.params[id]) {
        continue;
      }
      if (!ctx.params[id].valid) {
        return true;
      }
    }
    return false;
  });
</script>

<button
  class="flex p4 shadow rounded-lg transform transition-200 hover:scale-98 disabled:scale-100 relative pointer-events-auto"
  onclick={onClick}
  disabled={ctx.webviewData.loading || disabled}
  style:--button-bg-color={enableBackgroundColor}
  style:--button-disabled-bg-color={disableBackgroundColor}
>
  <Label {...title?.meta} />
</button>

<style>
  button {
    will-change: transform;
    background-color: var(--button-bg-color);
  }
  button:disabled {
    background-color: var(--button-disabled-bg-color);
  }
</style>
