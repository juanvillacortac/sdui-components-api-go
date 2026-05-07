<script lang="ts">
  import Label from "./Label.svelte";
  import type { IconMeta } from "./types";
  import type { LabelMeta } from "./types.ts";

  let {
    paddingLeft = 0,
    paddingRight = 0,
    icon,
    label,
  }: {
    paddingLeft?: number;
    paddingRight?: number;
    icon: IconMeta;
    label: LabelMeta;
  } = $props();

  let imageSize = label?.textSize ? label.textSize + 12 : 28;
</script>

<div class="flex w-full">
  {#if paddingLeft > 0}
    <div style="width: {paddingLeft}px;"></div>
  {/if}
  <img
    src={icon?.icon}
    alt="Icon"
    style="width: {imageSize}px; height: {imageSize}px;"
    class="inline-block mr-2"
  />
  <div class="flex flex-row flex-1 items-center">
    <Label {...label} />
  </div>
  {#if paddingRight > 0}
    <div style="width: {paddingRight}px;"></div>
  {/if}
</div>

<style>
</style>
