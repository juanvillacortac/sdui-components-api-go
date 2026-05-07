<script lang="ts">
  import { untrack } from "svelte";
  import RadioButton from "./base/RadioButton.svelte";
  import type {
    BottomSheetMeta,
    LabelMeta,
    RadioButtonOption,
  } from "./base/types";
  import ComponentTitle from "./base/ComponentTitle.svelte";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  interface RadioButtonGroupMeta {
    id?: string;
    title?: { meta: LabelMeta };
    bottomSheet?: BottomSheetMeta;
    options?: RadioButtonOption[];
    selectedValue?: string;
  }

  let { id, title, bottomSheet, options, selectedValue }: RadioButtonGroupMeta =
    $props();

  let selected: string | undefined = $state(selectedValue);

  $effect(() => {
    if (!id || !options?.length) {
      return;
    }
    const value = selected || untrack(() => selectedValue);
    ctx.params[id] = {
      valid: !!selected,
      value,
    };
  });
</script>

<div class="flex flex-col w-full space-y-2">
  {#if title}
    <ComponentTitle {title} {bottomSheet} />
  {/if}
  <div class="flex flex-col">
    <div class="w-full flex justify-end">
      {#if id}
        <RadioButton {options} alignment="left" bind:selected />
      {:else}
        <RadioButton {options} alignment="left" />
      {/if}
    </div>
  </div>
</div>
