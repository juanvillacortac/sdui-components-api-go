<script lang="ts">
  import { scale } from "svelte/transition";
  import Label from "./base/Label.svelte";
  import type { BottomSheetMeta, LabelMeta } from "./base/types";
  import CheckboxButton from "./base/CheckboxButton.svelte";
  import ComponentTitle from "./base/ComponentTitle.svelte";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  interface CheckboxMeta {
    id?: string;
    title?: { meta: LabelMeta };
    titleHelp?: { meta: LabelMeta };
    selectedValue?: boolean;
    bottomSheet?: BottomSheetMeta;
    required?: boolean;
  }

  let {
    id,
    title,
    titleHelp,
    selectedValue = false,
    bottomSheet,
    required,
  }: CheckboxMeta = $props();

  let selected = $state(selectedValue);

  $effect(() => {
    if (!id) {
      return;
    }
    ctx.params[id] = {
      valid: required ? !!selected : true,
      value: selected,
    };
  });
</script>

<div class="flex flex-col w-full space-y-4">
  {#if titleHelp}
    <ComponentTitle title={titleHelp} {bottomSheet} />
  {/if}
  <div class="flex space-x-2 justify-between items-center">
    <CheckboxButton bind:selected />
    {#if title?.meta}
      <Label {...title?.meta} textAlignment="left" />
    {/if}
  </div>
</div>
