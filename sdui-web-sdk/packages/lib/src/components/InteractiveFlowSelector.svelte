<script lang="ts">
  import getWebviewContext from "../context.svelte";
  import FlowSelector from "./base/FlowSelector.svelte";
  import type { FlowSelectorMeta } from "./base/types";

  const ctx = getWebviewContext();

  let props: FlowSelectorMeta = $props();

  let value: any = $state({});
  let isValid = $state(true);

  $effect(() => {
    [value];
    if (!props.id) {
      return;
    }
    const val = {
      valid: isValid,
      value,
    };
    ctx.params[props.id!] = val;
  });
</script>

<FlowSelector {...props} bind:value bind:valid={isValid} />
