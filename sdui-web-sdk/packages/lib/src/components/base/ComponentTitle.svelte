<script lang="ts">
  import BottomSheetIcon from "./BottomSheetIcon.svelte";
  import Label from "./Label.svelte";
  import type { BottomSheetMeta, LabelMeta } from "./types";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let {
    title,
    bottomSheet,
  }: {
    title?: {
      meta?: LabelMeta;
    };
    bottomSheet?: BottomSheetMeta;
  } = $props();
</script>

{#if title?.meta?.text || bottomSheet}
  <div class="flex w-full justify-between">
    <Label {...title?.meta} textAlignment="left" />
    {#if bottomSheet}
      <button
        style="color: {ctx.webviewData.accent_color}"
        class="flex -my1"
        type="button"
        onclick={() => {
          if (!bottomSheet) return;
          ctx.bottomsheet = {
            open: true,
            content: bottomSheet,
          };
        }}
      >
        <BottomSheetIcon class="flex w-full h-full w-24px h-24px" />
      </button>
    {/if}
  </div>
{/if}
