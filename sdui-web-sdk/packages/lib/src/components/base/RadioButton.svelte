<script lang="ts">
  import { scale } from "svelte/transition";
  import Label from "./Label.svelte";
  import type { RadioButtonOption } from "./types";
  import { expoOut } from "svelte/easing";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let {
    options,
    alignment = "left",
    selected = $bindable(),
  }: {
    options?: RadioButtonOption[];
    alignment?: "left" | "right" | string;
    selected?: string;
  } = $props();
</script>

{#if options}
  <div
    class="w-full flex items-center space-x-2 {alignment == 'right'
      ? 'justify-end'
      : 'justify-start'}
    "
  >
    {#each options as option, idx (option.id || idx)}
      <div class="flex items-center space-x-2 p2px">
        <span>
          <Label {...option.label?.meta} leadingNone />
        </span>
        <button
          onclick={() => {
            if (option.id) {
              selected = option.id;
            }
          }}
          type="button"
          class="flex m-2px w-18px h-18px min-w-18px min-h-18px outline outline-2px rounded-full flex items-center justify-center bg-white overflow-hidden"
          style="outline-color: {ctx.webviewData.accent_color ||
            option.label?.meta.textColor};"
        >
          {#if selected == option.id}
            <div
              in:scale={{
                duration: 200,
                easing: expoOut,
                start: 0.2,
                opacity: 0,
              }}
              out:scale={{
                duration: 600,
                easing: expoOut,
                start: 2.0,
                opacity: 0,
              }}
              class="flex w-12px h-12px rounded-full"
              style="background-color: {ctx.webviewData.accent_color ||
                option.label?.meta.textColor};"
            ></div>
          {/if}
        </button>
      </div>
    {/each}
  </div>
{/if}
