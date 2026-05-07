<script lang="ts">
  import { scale } from "svelte/transition";
  import { expoOut } from "svelte/easing";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let { selected = $bindable(false) }: { selected: boolean } = $props();
</script>

<button
  onclick={() => {
    selected = !selected;
  }}
  type="button"
  class="flex m-2px w-20px h-20px min-w-20px min-h-20px outline outline-2px rounded flex items-center justify-center bg-white overflow-hidden relative"
  style="outline-color: {ctx.webviewData.accent_color};"
>
  {#if selected}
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
      class="flex w-full h-full absolute"
      style="background-color: {ctx.webviewData.accent_color};"
    ></div>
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
      class="w-full h-full flex i-material-symbols:check-rounded text-white"
    ></div>
  {/if}
</button>
