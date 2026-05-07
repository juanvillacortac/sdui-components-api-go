<script lang="ts">
  import Label from "./base/Label.svelte";
  import type { BottomSheetMeta, LabelMeta } from "./base/types";
  import CheckboxButton from "./base/CheckboxButton.svelte";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  interface CheckboxMeta {
    id?: string;
    titleWithLink?: { meta: LabelMeta };
    defaultValue?: boolean;
    bottomSheet?: BottomSheetMeta;
    required?: boolean;
  }

  let {
    id,
    titleWithLink,
    defaultValue = false,
    bottomSheet,
    required,
  }: CheckboxMeta = $props();

  let selected = $state(defaultValue);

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

<div class="flex space-x-2 justify-between items-center">
  <CheckboxButton bind:selected />
  {#if titleWithLink?.meta}
    <Label
      {...titleWithLink?.meta}
      textAlignment="left"
      linkTextBottomSheet={bottomSheet}
    />
  {/if}
</div>
