<script lang="ts">
  import type { StatusChip } from "./types";
  let { text, color, dotColor }: StatusChip = $props();
</script>

<div
  class="inline-flex items-center px-3 py-1 rounded-full text-sm w-max"
  style="background-color: {color}; color: #003865;"
>
  <span
    class="inline-block w-2 h-2 rounded-full mr-2"
    style="background-color: {dotColor};"
  ></span>
  {text}
</div>
